-- 000001_create_users_table.up.sql
-- Why separate migration files?
-- Separation of database schema changes into sequential versioned files (up and down)
-- allows tools like golang-migrate to apply and rollback schema upgrades safely and reliably.

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
