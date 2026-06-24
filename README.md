# Exam Seat Allocation Engine

A backend system built with **Golang + Gin** that assigns exam slots and centres to candidates while following specific allocation rules.

---

## Tech Stack

- **Language:** Golang 1.26
- **Framework:** Gin
- **Database:** MySQL 8.0
- **Cache:** Redis 7.0
- **Containerization:** Docker + Docker Compose

---

## Project Structure

exam-allocation/

├── cmd/

│   ├── main.go              # Entry point

│   └── routes.go            # Route definitions

├── config/

│   └── config.go            # Environment config loader

├── db/

│   └── schema.sql           # DB schema + seed data

├── internal/

│   ├── handler/

│   │   └── handler.go       # API handlers

│   ├── models/

│   │   └── models.go        # Structs

│   ├── repository/

│   │   └── repository.go    # DB queries

│   └── service/

│       └── allocation_service.go  # Core allocation algorithm

├── .env                     # Environment variables

├── docker-compose.yml       # Docker services

├── Dockerfile               # App container

└── README.md

---

## Allocation Rules

1. **Time Window:** Exams only in 3 valid slots (09:00-10:30, 12:30-14:00, 16:00-17:30)
2. **Female Constraint:** Female candidates cannot be scheduled in last slot (16:00-17:30)
3. **PWD Constraint:** PWD candidates must be placed in PWD-friendly centers only
4. **Multiple Posts:** Same center, different slots, same date
5. **Capacity Constraint:** No center exceeds per-slot capacity
6. **Pending Status:** If allocation not possible, record marked as PENDING

---

## Exam Setup

| Slot | Time |
|------|------|
| Slot 1 | 09:00 – 10:30 |
| Slot 2 | 12:30 – 14:00 |
| Slot 3 | 16:00 – 17:30 (Last Slot) |

---

## Sample Data

### Candidates
| Registration | Name | Gender | Post | PWD |
|---|---|---|---|---|
| 101 | Abhay | M | Tech Assistant | NO |
| 101 | Abhay | M | Clerk | NO |
| 102 | Sonam | F | Clerk | NO |
| 103 | Ritika | F | Data Entry Operator | NO |
| 104 | Akshay | M | Tech Assistant | YES |

### Centers
| ID | Center | Capacity | PWD Friendly |
|---|---|---|---|
| 1 | MIT College Pune | 30 | YES |
| 2 | COEP Pune | 25 | NO |
| 3 | Government Engg College Pune | 20 | YES |

---

## Getting Started

### Prerequisites
- Docker Desktop
- Git

### Run the Project

**1. Clone the repository**
```bash
git clone https://github.com/dipti-dhanawate/exam-allocation.git
cd exam-allocation
```

**2. Start all services**
```bash
docker-compose up --build
```

This will:
- Start MySQL on port 3306
- Start Redis on port 6379
- Run schema.sql automatically (creates tables + seed data)
- Start Go server on port 8080

**3. Verify server is running**
```bash
curl http://localhost:8080/health
```

---

## API Documentation

### Base URL

http://localhost:8080/api/v1

---

### 1. Run Allocation Engine

**Endpoint:**
POST /allocate
**Description:** Runs the allocation engine for all candidates. Concurrency-safe using Redis distributed lock + MySQL transactions with SELECT FOR UPDATE.

**Request:** No body required

**Response:**
```json
{
    "success": true,
    "data": {
        "message": "Allocation completed",
        "allocated": 5,
        "pending": 0,
        "total": 5
    }
}
```

---

### 2. Get Allocation by Registration Number

**Endpoint:**
GET /allocation/{registration_number}

**Description:** Returns allocation details for all posts applied by a candidate.

**Example Request:**

GET /allocation/101
**Response (Allocated):**
```json
{
    "success": true,
    "data": {
        "registration_number": "101",
        "candidate_name": "Abhay",
        "posts": [
            {
                "applied_post": "Clerk",
                "status": "ALLOCATED",
                "center_name": "MIT College Pune",
                "slot_time": "09:00-10:30",
                "exam_date": "2025-09-15"
            },
            {
                "applied_post": "Tech Assistant",
                "status": "ALLOCATED",
                "center_name": "MIT College Pune",
                "slot_time": "12:30-14:00",
                "exam_date": "2025-09-15"
            }
        ]
    }
}
```

**Response (Pending):**
```json
{
    "success": true,
    "data": {
        "registration_number": "105",
        "candidate_name": "John",
        "posts": [
            {
                "applied_post": "Clerk",
                "status": "PENDING",
                "center_name": null,
                "slot_time": null,
                "exam_date": null
            }
        ]
    }
}
```

---

## Concurrency Safety

- **Redis Distributed Lock:** Prevents multiple `/allocate` calls running simultaneously
- **MySQL Transactions:** Uses `SELECT FOR UPDATE` to lock rows during seat allocation
- **In-process Mutex:** Secondary safety layer using `sync.Mutex`

---

## Health Check
GET http://localhost:8080/health
Response:
```json
{
    "status": "ok",
    "message": "Exam Allocation Engine is running"
}
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| DB_HOST | mysql | MySQL host |
| DB_PORT | 3306 | MySQL port |
| DB_USER | root | MySQL user |
| DB_PASSWORD | root123 | MySQL password |
| DB_NAME | exam_allocation | Database name |
| REDIS_HOST | redis | Redis host |
| REDIS_PORT | 6379 | Redis port |
| SERVER_PORT | 8080 | App server port |