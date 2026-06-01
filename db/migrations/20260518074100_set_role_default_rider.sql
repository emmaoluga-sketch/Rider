-- +goose Up
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'rider';
UPDATE users SET role = 'rider' WHERE role IS NULL OR role = '';

-- +goose Down
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'user';
-- Note: Down does not revert updated row values.
