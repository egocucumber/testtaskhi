-- +goose Up
CREATE TABLE departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id INTEGER REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX idx_departments_name_parent ON departments (name, COALESCE(parent_id, 0));

-- +goose Down
DROP TABLE IF EXISTS departments CASCADE;
