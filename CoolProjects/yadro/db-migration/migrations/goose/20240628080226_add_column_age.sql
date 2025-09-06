-- +boose Up
ALTER TABLE users ADD COLUMN age INT;
-- +boose Down
ALTER TABLE users DROP COLUMN age;
