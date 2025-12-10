Here is the complete `prd.md` file, now including the database schemas as a final section for a single, comprehensive reference document.

-----

````markdown
# PRD: Go vs. Rust API Performance Benchmark
**Document Version:** 3.0 (Includes Database Schemas)
**Author:** Muhammad Meidy Noor Al-Barry (123220079)
**Purpose:** To define the functional and technical requirements for two identical RESTful API applications (one in Golang, one in Rust) for a comparative performance analysis.

---

## 1. Overview

This document defines the functional requirements for a System Under Test (SUT). The SUT consists of two applications (Go, Rust) that are **functionally identical**. They will expose the same API endpoints defined below.

The application's runtime configuration (e.g., environment variables) will determine which database (PostgreSQL, MySQL, or MongoDB) it connects to. The test harness (k6) will be responsible for calling the correct endpoints for the database being tested.

## 2. System Architecture Principles

1.  **Functional Equivalence:** Both Go and Rust applications **MUST** produce the identical output (response body, headers, status code) for any given input (request).
2.  **Containerization:** Both applications **MUST** be built as lightweight, production-grade Docker containers.
3.  **Configuration:** Database connection details **MUST** be provided via environment variables.

## 3. Functional Requirements (The 24 Scenarios)

The API surface is defined below, mapped to the 24 scenarios from the master test plan.

### Category A: Routing & Web Handling (7 Scenarios)

These scenarios test the raw overhead of the web framework (routing, middleware, request/response parsing) and **MUST NOT** interact with the database. They use dummy data.

| ID | Scenario | Endpoint | Method | Description |
| :--- | :--- | :--- | :--- | :--- |
| **1** | Simple GET Request | `/ping` | `GET` | Serves a static `GET` (ping) to measure baseline overhead. |
| **2** | GET with Path Parameter | `/echo/{param}` | `GET` | Serves a dynamic `GET` with a path parameter (dummy response). |
| **3** | GET with Query Parameters | `/products` | `GET` | Serves a `GET` with query params (dummy response). |
| **4** | Simple POST with JSON Body | `/simple-post` | `POST` | Receives and validates a small JSON body (<1KB). |
| **5** | Large POST with JSON Body | `/large-post` | `POST` | Receives and validates a large JSON body (~5MB). |
| **6** | Middleware Processing | `/protected` | `GET` | Endpoint protected by middleware (e.g., checking for a static token). |
| **7** | File Upload (Multipart) | `/upload` | `POST` | Receives and processes a file via `multipart/form-data`. |

---

### Category B & C: SQL Database Interaction (10 Scenarios)

These endpoints will be tested against both PostgreSQL (Category B) and MySQL (Category C).

| ID (B/C) | Scenario | Endpoint | Method | Description |
| :--- | :--- | :--- | :--- | :--- |
| **8 / 13** | Simple Read (SELECT) | `/items/{id}` | `GET` | Fetches a single `item` record by its primary key. |
| **9 / 14** | Complex Read (JOIN) | `/users/{id}/items` | `GET` | Fetches a `user` and all their associated `items` (SQL JOIN). |
| **10 / 15** | Simple Write (INSERT) | `/items` | `POST` | Inserts a single `item` record into the table. |
| **11 / 16** | Bulk Write (Transaction) | `/logs/bulk` | `POST` | Inserts 10,000 `log` records within a single transaction. |
| **12 / 17** | UPDATE Operation | `/items/update-sql-batch` | `PUT` | Updates one column for 1,000 `items` matching a `WHERE` clause. |

---

### Category D: MongoDB Interaction (7 Scenarios)

These endpoints are specific to MongoDB and will be tested against the Mongo database.

| ID | Scenario | Endpoint | Method | Description |
| :--- | :--- | :--- | :--- | :--- |
| **18** | Simple Read (Find by ID) | `/items/{id}` | `GET` | Fetches a single `item` document by its `_id`. (Same endpoint as SQL). |
| **19** | Complex Read (Filter) | `/items/filter` | `GET` | Finds `items` documents based on a filter on an indexed field. |
| **20** | Aggregation Pipeline | `/reviews/stats` | `GET` | Runs an aggregation pipeline on the `reviews` collection. |
| **21** | Simple Write (InsertOne) | `/reviews` | `POST` | Inserts a single `review` document. |
| **22** | Bulk Write (InsertMany) | `/logs/bulk` | `POST` | Inserts 10,000 `log` documents in a single batch operation. (Same endpoint as SQL). |
| **23** | Update One Operation | `/items/update-one/{id}` | `PUT` | Updates a single field in one `item` document, found by `_id`. |
| **24** | Update Many Operation | `/items/update-mongo-many` | `PUT` | Updates a field for all `items` documents matching a filter. |

---

## 4. 🗄️ Database Schemas

These are the official schemas to be created by the `seed` script before testing begins.

### 4.A. PostgreSQL Schema

```sql
/* Drop tables in reverse order of dependency */
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS logs;

/* Table for 'users' (parent table for JOINs) */
CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE
);

/* Table for 'items' (main transactional table) */
CREATE TABLE items (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    category VARCHAR(100),
    user_id VARCHAR(36) NOT NULL,
    
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
);

/* Table for 'logs' (for Bulk Write scenario) */
CREATE TABLE logs (
    id BIGSERIAL PRIMARY KEY,
    level VARCHAR(20) NOT NULL,
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

/* Indexes for performance */
CREATE INDEX idx_items_user_id ON items(user_id);
CREATE INDEX idx_items_category ON items(category);
````

### 4.B. MySQL Schema

```sql
/* Drop tables safely */
SET FOREIGN_KEY_CHECKS = 0;
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS logs;
SET FOREIGN_KEY_CHECKS = 1;

/* Table for 'users' (parent table for JOINs) */
CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE
) ENGINE=InnoDB;

/* Table for 'items' (main transactional table) */
CREATE TABLE items (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    category VARCHAR(100),
    user_id VARCHAR(36) NOT NULL,
    
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE,
        
    INDEX idx_items_category (category)
) ENGINE=InnoDB;

/* Table for 'logs' (for Bulk Write scenario) */
CREATE TABLE logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    level VARCHAR(20) NOT NULL,
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;
```

### 4.C. MongoDB Schema (Collections)

The `seed` script will automatically create these collections. Indexes should be created by the script for fair comparison.

  * **`users` Collection:**

      * `_id` (String, UUID)
      * `username` (String)

  * **`items` Collection:**

      * `_id` (String, UUID)
      * `name` (String)
      * `price` (Number)
      * `category` (String) -\> *Should have an index*
      * `user_id` (String, UUID) -\> *Should have an index*

  * **`logs` Collection:**

      * `_id` (ObjectId, auto-generated)
      * `level` (String)
      * `message` (String)
      * `created_at` (ISODate, auto-generated)

  * **`reviews` Collection:** (MongoDB-specific)

      * `_id` (ObjectId, auto-generated)
      * `product_id` (String, UUID from `items`) -\> *Should have an index*
      * `rating` (Number)
      * `comment` (String)

<!-- end list -->

```
```