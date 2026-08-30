# API Students - PostgreSQL & Repository Pattern

Aplikasi REST API backend untuk manajemen data mahasiswa yang dibangun menggunakan Go (Golang), Fiber v2, dan PostgreSQL dengan penerapan Repository Pattern.

## 1. Skema Tabel (Database Schema)
Tabel utama yang digunakan dalam aplikasi ini adalah `students`:

```sql
CREATE TABLE IF NOT EXISTS students (
    id SERIAL PRIMARY KEY,
    nim VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    grade NUMERIC(5,2) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Batasan UNIQUE untuk menjaga keunikan NIM (Case-Insensitive)
CREATE UNIQUE INDEX IF NOT EXISTS students_nim_lower_key ON students (LOWER(nim));

-- Indeks tambahan untuk mempercepat proses pencarian nama (ILIKE)
CREATE INDEX IF NOT EXISTS students_name_lower_idx ON students (LOWER(name));