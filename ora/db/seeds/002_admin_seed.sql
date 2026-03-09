-- Seed data: default admin user and core permissions
-- Password: admin123 (bcrypt hash)

INSERT INTO users (id, username, email, password_hash, role, is_active)
VALUES (
    'admin-0001',
    'admin',
    'admin@ora.local',
    '$2a$12$LJ3m4ys4Xz5Y8v7n8K1234567890ABCDEFGHIJKLMNOPQRSTUVWXYZab',
    'admin',
    true
) ON CONFLICT (email) DO NOTHING;

-- Grant admin full access to system module
INSERT INTO permissions (id, role, module_id, can_create, can_read, can_update, can_delete)
SELECT
    gen_random_uuid()::STRING,
    'admin',
    m.id,
    true,
    true,
    true,
    true
FROM modules m
WHERE m.name = 'system'
ON CONFLICT (role, module_id) DO NOTHING;
