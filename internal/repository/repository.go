package repository

import (
	"database/sql"
	"exam-allocation/internal/models"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ─── Candidates ────────────────────────────────────────────────

func (r *Repository) GetAllCandidates() ([]models.Candidate, error) {
	rows, err := r.db.Query(`
		SELECT id, registration_number, candidate_name, gender, applied_post, is_pwd, created_at
		FROM candidates
		ORDER BY registration_number, applied_post
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []models.Candidate
	for rows.Next() {
		var c models.Candidate
		if err := rows.Scan(&c.ID, &c.RegistrationNumber, &c.CandidateName, &c.Gender, &c.AppliedPost, &c.IsPWD, &c.CreatedAt); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, nil
}

func (r *Repository) GetCandidatesByRegistration(regNo string) ([]models.Candidate, error) {
	rows, err := r.db.Query(`
		SELECT id, registration_number, candidate_name, gender, applied_post, is_pwd, created_at
		FROM candidates
		WHERE registration_number = ?
	`, regNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []models.Candidate
	for rows.Next() {
		var c models.Candidate
		if err := rows.Scan(&c.ID, &c.RegistrationNumber, &c.CandidateName, &c.Gender, &c.AppliedPost, &c.IsPWD, &c.CreatedAt); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, nil
}

// ─── Centers ────────────────────────────────────────────────

func (r *Repository) GetAllCenters() ([]models.Center, error) {
	rows, err := r.db.Query(`
		SELECT id, center_name, capacity, is_pwd_friendly, created_at 
		FROM centers
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var centers []models.Center
	for rows.Next() {
		var c models.Center
		if err := rows.Scan(&c.ID, &c.CenterName, &c.Capacity, &c.IsPWDFriendly, &c.CreatedAt); err != nil {
			return nil, err
		}
		centers = append(centers, c)
	}
	return centers, nil
}

// ─── Slots ────────────────────────────────────────────────

func (r *Repository) GetAllSlots() ([]models.ExamSlot, error) {
	rows, err := r.db.Query(`
		SELECT id, slot_time, exam_date, is_last_slot, created_at 
		FROM exam_slots 
		ORDER BY exam_date, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []models.ExamSlot
	for rows.Next() {
		var s models.ExamSlot
		if err := rows.Scan(&s.ID, &s.SlotTime, &s.ExamDate, &s.IsLastSlot, &s.CreatedAt); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}
	return slots, nil
}

// ─── Capacity ────────────────────────────────────────────────

func (r *Repository) GetCapacityForUpdate(tx *sql.Tx, centerID, slotID int64) (*models.CenterSlotCapacity, error) {
	var cap models.CenterSlotCapacity
	err := tx.QueryRow(`
		SELECT id, center_id, slot_id, allocated_count
		FROM center_slot_capacity
		WHERE center_id = ? AND slot_id = ?
		FOR UPDATE
	`, centerID, slotID).Scan(&cap.ID, &cap.CenterID, &cap.SlotID, &cap.AllocatedCount)
	if err != nil {
		return nil, err
	}
	return &cap, nil
}

func (r *Repository) IncrementCapacity(tx *sql.Tx, centerID, slotID int64) error {
	_, err := tx.Exec(`
		UPDATE center_slot_capacity
		SET allocated_count = allocated_count + 1
		WHERE center_id = ? AND slot_id = ?
	`, centerID, slotID)
	return err
}

// ─── Allocations ────────────────────────────────────────────────

func (r *Repository) UpsertAllocation(tx *sql.Tx, regNo, post string, centerID, slotID *int64, status string) error {
	_, err := tx.Exec(`
		INSERT INTO allocations (registration_number, applied_post, center_id, slot_id, status)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			center_id = VALUES(center_id),
			slot_id   = VALUES(slot_id),
			status    = VALUES(status)
	`, regNo, post, centerID, slotID, status)
	return err
}

func (r *Repository) ResetAllocations() error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM allocations`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE center_slot_capacity SET allocated_count = 0`); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *Repository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

// ─── Get Allocations ────────────────────────────────────────────────

func (r *Repository) GetAllocationsByRegistration(regNo string) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(`
		SELECT
			a.registration_number,
			c2.candidate_name,
			a.applied_post,
			a.status,
			cn.center_name,
			es.slot_time,
			DATE_FORMAT(es.exam_date, '%Y-%m-%d') as exam_date
		FROM allocations a
		LEFT JOIN centers cn ON cn.id = a.center_id
		LEFT JOIN exam_slots es ON es.id = a.slot_id
		JOIN candidates c2 ON c2.registration_number = a.registration_number
		WHERE a.registration_number = ?
		GROUP BY a.id, a.registration_number, c2.candidate_name, a.applied_post, 
				 a.status, cn.center_name, es.slot_time, es.exam_date
	`, regNo)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var (
			regNumber     string
			candidateName string
			appliedPost   string
			status        string
			centerName    sql.NullString
			slotTime      sql.NullString
			examDate      sql.NullString
		)
		if err := rows.Scan(&regNumber, &candidateName, &appliedPost, &status, &centerName, &slotTime, &examDate); err != nil {
			return nil, err
		}
		row := map[string]interface{}{
			"registration_number": regNumber,
			"candidate_name":      candidateName,
			"applied_post":        appliedPost,
			"status":              status,
			"center_name":         nil,
			"slot_time":           nil,
			"exam_date":           nil,
		}
		if centerName.Valid {
			row["center_name"] = centerName.String
		}
		if slotTime.Valid {
			row["slot_time"] = slotTime.String
		}
		if examDate.Valid {
			row["exam_date"] = examDate.String
		}
		results = append(results, row)
	}
	return results, nil
}
