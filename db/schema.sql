-- ============================================================
-- Exam Seat Allocation Engine - Database Schema
-- ============================================================

CREATE DATABASE IF NOT EXISTS exam_allocation;
USE exam_allocation;

-- Candidates table
CREATE TABLE IF NOT EXISTS candidates (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    registration_number VARCHAR(20) NOT NULL,
    candidate_name VARCHAR(100) NOT NULL,
    gender ENUM('M', 'F') NOT NULL,
    applied_post VARCHAR(100) NOT NULL,
    is_pwd BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_registration_number (registration_number)
);

-- Centers table
CREATE TABLE IF NOT EXISTS centers (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    center_name VARCHAR(150) NOT NULL,
    capacity INT NOT NULL,
    is_pwd_friendly BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Exam slots table
CREATE TABLE IF NOT EXISTS exam_slots (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    slot_time VARCHAR(20) NOT NULL,
    exam_date DATE NOT NULL,
    is_last_slot BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Allocations table
CREATE TABLE IF NOT EXISTS allocations (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    registration_number VARCHAR(20) NOT NULL,
    applied_post VARCHAR(100) NOT NULL,
    center_id BIGINT NULL,
    slot_id BIGINT NULL,
    status ENUM('ALLOCATED', 'PENDING') NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (center_id) REFERENCES centers(id),
    FOREIGN KEY (slot_id) REFERENCES exam_slots(id),
    INDEX idx_reg_number (registration_number),
    UNIQUE KEY uq_reg_post (registration_number, applied_post)
);

-- Center slot capacity tracking
CREATE TABLE IF NOT EXISTS center_slot_capacity (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    center_id BIGINT NOT NULL,
    slot_id BIGINT NOT NULL,
    allocated_count INT NOT NULL DEFAULT 0,
    FOREIGN KEY (center_id) REFERENCES centers(id),
    FOREIGN KEY (slot_id) REFERENCES exam_slots(id),
    UNIQUE KEY uq_center_slot (center_id, slot_id)
);

-- ============================================================
-- Seed Data
-- ============================================================

-- Centers
INSERT INTO centers (id, center_name, capacity, is_pwd_friendly) VALUES
(1, 'MIT College Pune', 30, TRUE),
(2, 'COEP Pune', 25, FALSE),
(3, 'Government Engg College Pune', 20, TRUE);

-- Exam Slots
INSERT INTO exam_slots (id, slot_time, exam_date, is_last_slot) VALUES
(1, '09:00-10:30', '2025-09-15', FALSE),
(2, '12:30-14:00', '2025-09-15', FALSE),
(3, '16:00-17:30', '2025-09-15', TRUE);

-- Initialize center_slot_capacity
INSERT INTO center_slot_capacity (center_id, slot_id, allocated_count)
SELECT c.id, s.id, 0
FROM centers c
CROSS JOIN exam_slots s;

-- Candidates
INSERT INTO candidates (registration_number, candidate_name, gender, applied_post, is_pwd) VALUES
('101', 'Abhay', 'M', 'Tech Assistant', FALSE),
('101', 'Abhay', 'M', 'Clerk', FALSE),
('102', 'Sonam', 'F', 'Clerk', FALSE),
('103', 'Ritika', 'F', 'Data Entry Operator', FALSE),
('104', 'Akshay', 'M', 'Tech Assistant', TRUE);