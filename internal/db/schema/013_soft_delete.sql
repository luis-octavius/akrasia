-- +goose Up
-- Soft delete: a deleted task disappears from every list but its history
-- rows stay linked, so the year review can still show what was done with
-- it. The name unique indexes become partial to free the name for reuse.
ALTER TABLE todos ADD COLUMN deleted_at TIMESTAMP;

DROP INDEX todos_top_level_name;
DROP INDEX todos_subtask_name;
CREATE UNIQUE INDEX todos_top_level_name ON todos (name) WHERE parent_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX todos_subtask_name ON todos (parent_id, name) WHERE parent_id IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
DROP INDEX todos_top_level_name;
DROP INDEX todos_subtask_name;
CREATE UNIQUE INDEX todos_top_level_name ON todos (name) WHERE parent_id IS NULL;
CREATE UNIQUE INDEX todos_subtask_name ON todos (parent_id, name) WHERE parent_id IS NOT NULL;
ALTER TABLE todos DROP COLUMN deleted_at;
