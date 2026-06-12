# Senior Go Backend Assignment: User & Date of Birth API

This repository contains a production-grade, clean-architecture REST API in Go for managing users and calculating their ages dynamically from their date of birth.

---

## Technical Stack & Libraries

- **Go (Golang)**: Core programming language.
- **Go Fiber**: A high-performance web framework inspired by Express (Node.js) built on top of Fasthttp, chosen for its speed, minimalistic routing, and low memory allocations.
- **PostgreSQL**: Robust open-source relational database.
- **SQLC**: Generates type-safe Go code from SQL queries.
- **Uber Zap**: Structured, low-allocation logging.
- **go-playground/validator**: Industry-standard structural validation validator.

---

## Directory Layout

This project follows a strict and highly structured clean-architecture pattern:

```text
├── cmd/
│   └── server/
│       └── main.go         # Bootstrapping, database connection, dependency injection & shutdown
├── config/
│   └── config.go       # Central environment loader (.env parsing via godotenv)
├── db/
│   ├── migrations/     # PostgreSQL SQL migration scripts (UP/DOWN)
│   │   ├── 000001_create_users_table.up.sql
│   │   └── 000001_create_users_table.down.sql
│   ├── queries.sql     # Declarative SQL query templates mapped to SQLC
│   └── sqlc/           # Generated SQLC Go files (db.go, models.go, users.sql.go)
├── internal/
│   ├── handler/        # HTTP handlers, payload binders, and status code mappers
│   │   └── user_handler.go
│   ├── repository/     # SQL database access interfaces and implementations
│   │   └── user_repository.go
│   ├── service/        # Business logic, validations, and dynamic age calculations
│   │   └── user_service.go
│   ├── routes/         # Route definitions and global middleware mapping
│   │   └── routes.go
│   ├── middleware/     # Custom HTTP request logger and panic recovery
│   │   └── request_logger.go
│   ├── models/         # Network DTOs, API payloads, and validation tags
│   │   └── user.go
│   └── logger/         # Global Uber Zap wrapper for structured logging
│       └── logger.go
├── .env.example        # Environment variable baseline template
├── go.mod              # Module dependencies
├── sqlc.yaml           # SQLC code generator config
└── README.md           # Documentation
```

---

## Core Architecture & Interview Defense

If a technical interviewer asks about this design, be prepared to present the following defenses:

### 1. Handler -> Service -> Repository Layer Separation
* **Handler Layer**: Exclusively concerned with HTTP mechanics. It binds inputs (JSON, URL variables), validates content presence using the Service layer, maps business anomalies to relevant HTTP codes (e.g. `400 Bad Request` or `404 Not Found`), and outputs formatted JSON.
- **Service Layer**: House for the core business rules. Handlers call it to perform validations, execute calculations (like age parsing), and construct transactions. It is decoupled from raw transport details (like Fiber or HTTP) and datastore concerns.
- **Repository Layer**: Abstraction layer covering database driver mechanisms. It maps SQLC generated queries to standardized interface outputs.
- **Benefits**:
  - **Single Responsibility (SRP)**: Each layer solves one specific problem.
  - **Decoupling**: Swapping out Fiber for standard `net/http` or Gin requires modifying only the `handler` layer. Swapping Postgres for MongoDB requires modifying only the `repository` implementation.
  - **Unit Testing**: You can test the service layer in isolation by passing a mock `UserRepository` (no database connection required).

### 2. SQLC vs. Traditional ORMs (Gorm/Ent)
- **Performance**: ORMs rely heavily on reflection, dynamic query building, and runtime query parsing, creating CPU and memory overhead. SQLC parses queries *at build time* and compiles them to raw standard Go code using `database/sql`, yielding bare-metal performance.
- **Type-Safety**: SQLC compiles and checks your SQL syntax and database schemas against migration files. It is impossible to build the application if there is a column name typo or parameter mismatch, catching database errors at compile time rather than runtime.
- **Clarity**: Rather than translating complex query logic to ORM method chaining, developers write clean PostgreSQL dialects in `db/queries.sql`, keeping full control over indexes and execution plans.

### 3. Dynamic Age Calculation
- **Anti-Pattern (Storing Age)**: Age is a volatile, time-dependent attribute. Storing age in the database is a database design mistake; the value becomes stale after 24 hours for some users, requiring daily cron sweeps to recalculate and update columns.
- **Solution (Dynamic Calculation)**: Storing the date of birth (DOB) as a static date is normalized. We calculate the age dynamically at runtime using the server's time package.
- **Leap Year and Month Correctness**: Simply subtracting birth year from current year is incorrect if the user's birthday has not yet occurred this year. We compare the current month/day with the user's birth month/day:
  ```go
  func calculateAge(dob time.Time) int {
      now := time.Now()
      age := now.Year() - dob.Year()
      if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
          age--
      }
      return age
  }
  ```
  This is 100% correct, handles leap years natively, and contains zero approximations (no division by `365.25`).

---

## API Endpoints

### 1. Create User
- **Method**: `POST`
- **URL**: `/users`
- **Request Body**:
  ```json
  {
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```
- **Response Codes**:
  - `201 Created`: User successfully registered.
  - `400 Bad Request`: Payload missing name/dob, invalid date format, or DOB in the future.
- **Response Payload**:
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```

### 2. Get User Detail
- **Method**: `GET`
- **URL**: `/users/:id`
- **Response Codes**:
  - `200 OK`: Details returned with computed age.
  - `404 Not Found`: User ID does not exist.
  - `400 Bad Request`: Invalid format parameter.
- **Response Payload**:
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  }
  ```

### 3. List All Users
- **Method**: `GET`
- **URL**: `/users`
- **Response Codes**:
  - `200 OK`: Array of users list.
- **Response Payload**:
  ```json
  [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 35
    }
  ]
  ```

### 4. Update User
- **Method**: `PUT`
- **URL**: `/users/:id`
- **Request Body**:
  ```json
  {
    "name": "Alice Cooper",
    "dob": "1990-05-12"
  }
  ```
- **Response Codes**:
  - `200 OK`: Update completed.
  - `400 Bad Request`: Validation failure.
  - `404 Not Found`: User does not exist.
- **Response Payload**:
  ```json
  {
    "id": 1,
    "name": "Alice Cooper",
    "dob": "1990-05-12"
  }
  ```

### 5. Delete User
- **Method**: `DELETE`
- **URL**: `/users/:id`
- **Response Codes**:
  - `204 No Content`: Successful deletion.
  - `404 Not Found`: User does not exist.

---

## Setup & Running Guide

### 1. Database Migrations
You can run migrations using `golang-migrate` command line tool or execute the schema manually:

```bash
# Applying schema migrations using golang-migrate CLI
migrate -path db/migrations -database "postgres://postgres:postgres@localhost:5432/user_dob_db?sslmode=disable" up
```

Alternatively, run the SQL script in `db/migrations/000001_create_users_table.up.sql` directly inside your SQL editor.

### 2. Run Locally
1. Clone the project and initialize environmental configurations:
   ```bash
   cp .env.example .env
   ```
2. Adjust details inside `.env` if necessary (e.g. database credentials).
3. Download Go modules:
   ```bash
   go mod download
   ```
4. Start the server:
   ```bash
   go run cmd/server/main.go
   ```

### 3. Regenerating SQLC (Optional)
If you modify `db/queries.sql` or schemas under `db/migrations`, run SQLC to refresh the compiled Go outputs:
```bash
sqlc generate
```
