-- +goose Up
-- +goose StatementBegin

CREATE TABLE departments (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id BIGINT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_departments_parent
        FOREIGN KEY (parent_id)
        REFERENCES departments(id)
        ON DELETE CASCADE,

    CONSTRAINT chk_departments_name_not_empty
        CHECK (length(trim(name)) > 0)
);

CREATE UNIQUE INDEX uniq_department_name_per_parent
ON departments(parent_id, lower(trim(name)));

CREATE TABLE employees (
    id BIGSERIAL PRIMARY KEY,
    department_id BIGINT NOT NULL,
    full_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    hired_at DATE NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_employees_department
        FOREIGN KEY (department_id)
        REFERENCES departments(id)
        ON DELETE CASCADE,

    CONSTRAINT chk_employees_full_name_not_empty
        CHECK (length(trim(full_name)) > 0),

    CONSTRAINT chk_employees_position_not_empty
        CHECK (length(trim(position)) > 0)
);

CREATE INDEX idx_employees_department_id
ON employees(department_id);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;

-- +goose StatementEnd
