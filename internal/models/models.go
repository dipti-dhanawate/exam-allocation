package models

import "time"

// Candidate represents a candidate with one applied post
type Candidate struct {
	ID                 int64     `json:"id"`
	RegistrationNumber string    `json:"registration_number"`
	CandidateName      string    `json:"candidate_name"`
	Gender             string    `json:"gender"`
	AppliedPost        string    `json:"applied_post"`
	IsPWD              bool      `json:"is_pwd"`
	CreatedAt          time.Time `json:"created_at"`
}

// Center represents an exam center
type Center struct {
	ID            int64     `json:"id"`
	CenterName    string    `json:"center_name"`
	Capacity      int       `json:"capacity"`
	IsPWDFriendly bool      `json:"is_pwd_friendly"`
	CreatedAt     time.Time `json:"created_at"`
}

// ExamSlot represents an exam time slot
type ExamSlot struct {
	ID         int64     `json:"id"`
	SlotTime   string    `json:"slot_time"`
	ExamDate   time.Time `json:"exam_date"`
	IsLastSlot bool      `json:"is_last_slot"`
	CreatedAt  time.Time `json:"created_at"`
}

// Allocation represents an exam seat allocation record
type Allocation struct {
	ID                 int64     `json:"id"`
	RegistrationNumber string    `json:"registration_number"`
	AppliedPost        string    `json:"applied_post"`
	CenterID           *int64    `json:"center_id"`
	SlotID             *int64    `json:"slot_id"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// CenterSlotCapacity tracks seats used per center per slot
type CenterSlotCapacity struct {
	ID             int64 `json:"id"`
	CenterID       int64 `json:"center_id"`
	SlotID         int64 `json:"slot_id"`
	AllocatedCount int   `json:"allocated_count"`
}

// AllocationResponse is returned by GET /allocation/{registration_number}
type AllocationResponse struct {
	RegistrationNumber string           `json:"registration_number"`
	CandidateName      string           `json:"candidate_name"`
	Posts              []PostAllocation `json:"posts"`
}

// PostAllocation is the allocation detail for a single post
type PostAllocation struct {
	AppliedPost string  `json:"applied_post"`
	Status      string  `json:"status"`
	CenterName  *string `json:"center_name"`
	SlotTime    *string `json:"slot_time"`
	ExamDate    *string `json:"exam_date"`
}