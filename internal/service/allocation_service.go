package service

import (
	"context"
	"exam-allocation/internal/models"
	"exam-allocation/internal/repository"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	allocateLockKey = "exam:allocate:lock"
	lockTTL         = 30 * time.Second
)

type AllocationService struct {
	repo  *repository.Repository
	redis *redis.Client
	mu    sync.Mutex
}

func NewAllocationService(repo *repository.Repository, rdb *redis.Client) *AllocationService {
	return &AllocationService{
		repo:  repo,
		redis: rdb,
	}
}

// ─── RunAllocation ─────────────────────────────────────────────
// Acquires distributed lock, runs engine, releases lock.
func (s *AllocationService) RunAllocation(ctx context.Context) (map[string]interface{}, error) {
	// Acquire Redis distributed lock
	ok, err := s.redis.SetNX(ctx, allocateLockKey, "1", lockTTL).Result()
	if err != nil {
		log.Printf("Redis lock error (proceeding with mutex): %v", err)
	} else if !ok {
		return nil, fmt.Errorf("allocation already in progress, please try again later")
	}
	defer s.redis.Del(ctx, allocateLockKey)

	// In-process lock as secondary safety
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reset previous allocations
	if err := s.repo.ResetAllocations(); err != nil {
		return nil, fmt.Errorf("failed to reset allocations: %w", err)
	}

	// Load all data
	candidates, err := s.repo.GetAllCandidates()
	if err != nil {
		return nil, fmt.Errorf("failed to load candidates: %w", err)
	}
	centers, err := s.repo.GetAllCenters()
	if err != nil {
		return nil, fmt.Errorf("failed to load centers: %w", err)
	}
	slots, err := s.repo.GetAllSlots()
	if err != nil {
		return nil, fmt.Errorf("failed to load slots: %w", err)
	}

	// Group candidates by registration number
	grouped := groupByRegistration(candidates)

	allocated := 0
	pending := 0

	for regNo, posts := range grouped {
		success := s.allocateCandidateGroup(regNo, posts, centers, slots)
		if success {
			allocated += len(posts)
		} else {
			pending += len(posts)
		}
	}

	return map[string]interface{}{
		"message":   "Allocation completed",
		"allocated": allocated,
		"pending":   pending,
		"total":     allocated + pending,
	}, nil
}

// ─── allocateCandidateGroup ────────────────────────────────────
// Handles allocation for one registration number (may have multiple posts).
func (s *AllocationService) allocateCandidateGroup(
	regNo string,
	posts []models.Candidate,
	centers []models.Center,
	slots []models.ExamSlot,
) bool {
	candidate := posts[0]
	isFemale := candidate.Gender == "F"
	isPWD := candidate.IsPWD

	// Filter eligible centers based on PWD constraint
	eligibleCenters := filterCenters(centers, isPWD)
	if len(eligibleCenters) == 0 {
		s.markAllPending(regNo, posts)
		return false
	}

	// Filter eligible slots (female cannot use last slot)
	eligibleSlots := filterSlots(slots, isFemale)

	// Check enough slots available for multiple posts
	if len(posts) > len(eligibleSlots) {
		log.Printf("[PENDING] reg=%s: not enough eligible slots", regNo)
		s.markAllPending(regNo, posts)
		return false
	}

	// Try each center
	for _, center := range eligibleCenters {
		if s.tryAllocateInCenter(regNo, posts, center, eligibleSlots) {
			return true
		}
	}

	log.Printf("[PENDING] reg=%s: no center/slot combo available", regNo)
	s.markAllPending(regNo, posts)
	return false
}

// ─── tryAllocateInCenter ──────────────────────────────────────
// Tries to allocate all posts in a single center with different slots.
// Uses DB transaction with SELECT FOR UPDATE for concurrency safety.
func (s *AllocationService) tryAllocateInCenter(
	regNo string,
	posts []models.Candidate,
	center models.Center,
	eligibleSlots []models.ExamSlot,
) bool {
	slotCombos := combinations(eligibleSlots, len(posts))

	for _, slotCombo := range slotCombos {
		tx, err := s.repo.BeginTx()
		if err != nil {
			log.Printf("Failed to begin tx: %v", err)
			return false
		}

		success := true
		for i := range posts {
			slot := slotCombo[i]

			cap, err := s.repo.GetCapacityForUpdate(tx, center.ID, slot.ID)
			if err != nil {
				log.Printf("GetCapacityForUpdate error: %v", err)
				success = false
				break
			}

			if cap.AllocatedCount >= center.Capacity {
				success = false
				break
			}

			if err := s.repo.IncrementCapacity(tx, center.ID, slot.ID); err != nil {
				log.Printf("IncrementCapacity error: %v", err)
				success = false
				break
			}
		}

		if success {
			if err := tx.Commit(); err != nil {
				log.Printf("Commit error: %v", err)
				return false
			}

			// Write allocation records
			writeTx, err := s.repo.BeginTx()
			if err != nil {
				return false
			}
			for i, post := range posts {
				slot := slotCombo[i]
				centerID := center.ID
				slotID := slot.ID
				if err := s.repo.UpsertAllocation(writeTx, regNo, post.AppliedPost, &centerID, &slotID, "ALLOCATED"); err != nil {
					writeTx.Rollback()
					return false
				}
			}
			if err := writeTx.Commit(); err != nil {
				return false
			}

			log.Printf("[ALLOCATED] reg=%s center=%s", regNo, center.CenterName)
			return true
		}

		tx.Rollback()
	}

	return false
}

// ─── markAllPending ────────────────────────────────────────────
func (s *AllocationService) markAllPending(regNo string, posts []models.Candidate) {
	tx, err := s.repo.BeginTx()
	if err != nil {
		log.Printf("Failed to begin tx for pending: %v", err)
		return
	}
	for _, post := range posts {
		if err := s.repo.UpsertAllocation(tx, regNo, post.AppliedPost, nil, nil, "PENDING"); err != nil {
			log.Printf("Failed to mark pending: %v", err)
			tx.Rollback()
			return
		}
	}
	tx.Commit()
}

// ─── GetAllocation ─────────────────────────────────────────────
func (s *AllocationService) GetAllocation(regNo string) (models.AllocationResponse, error) {
	results, err := s.repo.GetAllocationsByRegistration(regNo)
	if err != nil {
		return models.AllocationResponse{}, err
	}
	if len(results) == 0 {
		return models.AllocationResponse{}, fmt.Errorf("no allocation found for registration number: %s", regNo)
	}

	resp := models.AllocationResponse{
		RegistrationNumber: regNo,
		CandidateName:      fmt.Sprintf("%v", results[0]["candidate_name"]),
		Posts:              []models.PostAllocation{},
	}

	for _, r := range results {
		pa := models.PostAllocation{
			AppliedPost: fmt.Sprintf("%v", r["applied_post"]),
			Status:      fmt.Sprintf("%v", r["status"]),
		}
		if r["center_name"] != nil {
			v := fmt.Sprintf("%v", r["center_name"])
			pa.CenterName = &v
		}
		if r["slot_time"] != nil {
			v := fmt.Sprintf("%v", r["slot_time"])
			pa.SlotTime = &v
		}
		if r["exam_date"] != nil {
			v := fmt.Sprintf("%v", r["exam_date"])
			pa.ExamDate = &v
		}
		resp.Posts = append(resp.Posts, pa)
	}

	return resp, nil
}

// ─── Helpers ──────────────────────────────────────────────────

func groupByRegistration(candidates []models.Candidate) map[string][]models.Candidate {
	grouped := make(map[string][]models.Candidate)
	for _, c := range candidates {
		grouped[c.RegistrationNumber] = append(grouped[c.RegistrationNumber], c)
	}
	return grouped
}

func filterCenters(centers []models.Center, isPWD bool) []models.Center {
	if !isPWD {
		return centers
	}
	var filtered []models.Center
	for _, c := range centers {
		if c.IsPWDFriendly {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func filterSlots(slots []models.ExamSlot, isFemale bool) []models.ExamSlot {
	var filtered []models.ExamSlot
	for _, s := range slots {
		if isFemale && s.IsLastSlot {
			continue
		}
		filtered = append(filtered, s)
	}
	return filtered
}

func combinations(slots []models.ExamSlot, k int) [][]models.ExamSlot {
	if k == 0 {
		return [][]models.ExamSlot{{}}
	}
	if k > len(slots) {
		return nil
	}

	var result [][]models.ExamSlot
	var helper func(start int, current []models.ExamSlot)
	helper = func(start int, current []models.ExamSlot) {
		if len(current) == k {
			combo := make([]models.ExamSlot, k)
			copy(combo, current)
			result = append(result, combo)
			return
		}
		for i := start; i < len(slots); i++ {
			helper(i+1, append(current, slots[i]))
		}
	}
	helper(0, []models.ExamSlot{})
	return result
}
