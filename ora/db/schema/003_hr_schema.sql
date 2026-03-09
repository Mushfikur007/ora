-- =============================================================
-- ORA ERP  –  HR Module Schema
-- =============================================================

-- ─── Departments ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS departments (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name           STRING      NOT NULL,
    manager_id     UUID,
    parent_id      UUID        REFERENCES departments(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, name)
);

-- ─── Employees ───────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS employees (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    user_id        UUID        REFERENCES users(id),
    department_id  UUID        REFERENCES departments(id),
    employee_code  STRING      NOT NULL,
    first_name     STRING      NOT NULL,
    last_name      STRING      NOT NULL,
    job_title      STRING,
    employment_type STRING     NOT NULL DEFAULT 'full_time', -- full_time|part_time|contractor
    hire_date      DATE,
    termination_date DATE,
    base_salary    DECIMAL(18,2),
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    bank_details   JSONB,
    contact_info   JSONB,
    is_active      BOOL        NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, employee_code)
);

CREATE INDEX IF NOT EXISTS idx_employees_company    ON employees (company_id);
CREATE INDEX IF NOT EXISTS idx_employees_dept       ON employees (department_id);
CREATE INDEX IF NOT EXISTS idx_employees_user       ON employees (user_id);

-- ─── Payroll Runs ────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payroll_runs (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    period_start   DATE        NOT NULL,
    period_end     DATE        NOT NULL,
    status         STRING      NOT NULL DEFAULT 'draft', -- draft|processed|paid
    total_gross    DECIMAL(18,2) NOT NULL DEFAULT 0,
    total_deductions DECIMAL(18,2) NOT NULL DEFAULT 0,
    total_net      DECIMAL(18,2) NOT NULL DEFAULT 0,
    run_by         UUID        REFERENCES users(id),
    run_at         TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ─── Payroll Lines ───────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payroll_lines (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    payroll_run_id UUID        NOT NULL REFERENCES payroll_runs(id) ON DELETE CASCADE,
    employee_id    UUID        NOT NULL REFERENCES employees(id),
    gross_pay      DECIMAL(18,2) NOT NULL DEFAULT 0,
    deductions     JSONB       NOT NULL DEFAULT '{}',
    net_pay        DECIMAL(18,2) NOT NULL DEFAULT 0,
    payment_status STRING      NOT NULL DEFAULT 'pending',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_paylines_run  ON payroll_lines (payroll_run_id);
CREATE INDEX IF NOT EXISTS idx_paylines_emp  ON payroll_lines (employee_id);

-- ─── Leave Types ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS leave_types (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name           STRING      NOT NULL,
    days_per_year  INT         NOT NULL DEFAULT 0,
    is_paid        BOOL        NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, name)
);

-- ─── Leave Requests ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS leave_requests (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id    UUID        NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    leave_type_id  UUID        NOT NULL REFERENCES leave_types(id),
    start_date     DATE        NOT NULL,
    end_date       DATE        NOT NULL,
    days_count     INT         NOT NULL DEFAULT 1,
    reason         STRING,
    status         STRING      NOT NULL DEFAULT 'pending', -- pending|approved|rejected
    approved_by    UUID        REFERENCES employees(id),
    approved_at    TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_leave_req_emp    ON leave_requests (employee_id);
CREATE INDEX IF NOT EXISTS idx_leave_req_status ON leave_requests (status);

-- ─── Attendance ──────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS attendance (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id    UUID        NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    check_in       TIMESTAMPTZ NOT NULL,
    check_out      TIMESTAMPTZ,
    hours_worked   DECIMAL(6,2),
    source         STRING      NOT NULL DEFAULT 'manual', -- manual|biometric|mobile
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_attendance_emp  ON attendance (employee_id, check_in DESC);
