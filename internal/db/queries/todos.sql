-- name: AddTodo :one 
INSERT INTO todos (id, name, description, created_at, updated_at, concluded, expires_at, priority, is_daily, history_since, parent_id, due_time, recurrence, repeat_on)
VALUES (
  ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
)
RETURNING *;

-- name: ExtendHistorySince :exec
-- Moves a task's streak lower bound earlier when backfill records days
-- that predate it. Never moves it later (guarded by the WHERE), so it is
-- safe to call with any candidate date.
UPDATE todos
SET history_since = sqlc.arg(earliest)
WHERE id = sqlc.arg(id)
  AND (history_since IS NULL OR history_since > sqlc.arg(earliest));

-- name: GetTodos :many 
SELECT * FROM todos
WHERE deleted_at IS NULL
ORDER BY expires_at; 

-- name: GetDailyTodos :many 
SELECT * FROM todos 
WHERE is_daily = true AND deleted_at IS NULL; 

-- name: GetTodoByName :many
-- Candidates for a fuzzy name search, best first. Subtasks come with their
-- parent's name; on equal relevance a top-level task wins.
WITH ranked_todos AS (
  SELECT t.*,
    COALESCE(p.name, '') AS parent_name,
    CASE
    -- same text (case-insensitive; the caller passes a lowercase term)
    WHEN LOWER(t.name) = sqlc.arg(term) THEN 1
    -- begins with the term
    WHEN t.name LIKE sqlc.arg(term) || '%' THEN 2
    ELSE 3
    END AS relevance
  FROM todos t
  LEFT JOIN todos p ON p.id = t.parent_id
  WHERE t.name LIKE '%' || sqlc.arg(term) || '%'
    AND t.deleted_at IS NULL
)
SELECT * FROM ranked_todos
ORDER BY relevance, parent_name != '', name COLLATE NOCASE
LIMIT 20;

-- name: GetSubtaskByPath :one
-- The subtask written as "Parent/Subtask" (exact names, case-insensitive).
SELECT c.*, p.name AS parent_name
FROM todos c
JOIN todos p ON p.id = c.parent_id
WHERE LOWER(p.name) = sqlc.arg(parent) AND p.parent_id IS NULL
  AND LOWER(c.name) = sqlc.arg(child)
  AND c.deleted_at IS NULL;

-- name: GetIDByName :one 
SELECT id FROM todos 
WHERE name = ? AND deleted_at IS NULL;

-- name: UpdateTodoStatusById :one 
UPDATE todos 
SET concluded = 1, updated_at = datetime('now', 'localtime')
WHERE id = ?
RETURNING *;

-- name: UpdateTodo :one
-- Rewrites the editable fields of a task. history_since only gets a value
-- when it has none, so a one-off task turned daily starts its streak
-- window today and an existing window is never moved.
UPDATE todos
SET name = sqlc.arg(name),
    description = sqlc.arg(description),
    priority = sqlc.arg(priority),
    is_daily = sqlc.arg(is_daily),
    expires_at = sqlc.arg(expires_at),
    due_time = sqlc.arg(due_time),
    recurrence = sqlc.arg(recurrence),
    repeat_on = sqlc.arg(repeat_on),
    history_since = COALESCE(history_since, date('now', 'localtime')),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteTodoByID :exec
-- Soft delete: the row stays so its history remains linked for the year
-- review; it just stops showing up in every list.
UPDATE todos
SET deleted_at = datetime('now', 'localtime')
WHERE id = ?;

-- name: DeleteSubtasks :exec
UPDATE todos
SET deleted_at = datetime('now', 'localtime')
WHERE parent_id = ?;

-- name: ReopenTodo :exec
-- Undoes a parent's completion when it gets a pending subtask: a one-off
-- task is no longer concluded, a daily one loses today's history row.
UPDATE todos
SET concluded = 0, updated_at = datetime('now', 'localtime')
WHERE id = ?;

-- name: SetSubtasksRecurrence :exec
-- Subtasks follow their parent's recurrence.
UPDATE todos
SET is_daily = sqlc.arg(is_daily),
    recurrence = sqlc.arg(recurrence),
    repeat_on = sqlc.arg(repeat_on),
    history_since = COALESCE(history_since, date('now', 'localtime'))
WHERE parent_id = sqlc.arg(parent_id);

-- name: ClampSubtaskDates :exec
-- Keeps subtasks due no later than their parent.
UPDATE todos
SET expires_at = sqlc.arg(expires_at)
WHERE parent_id = sqlc.arg(parent_id) AND expires_at > sqlc.arg(expires_at);

-- name: CheckExpired :many 
SELECT * FROM todos 
WHERE expires_at < datetime('now') AND is_daily = false AND deleted_at IS NULL
ORDER BY expires_at DESC;

-- name: AutoCompleteDelete :one 
SELECT name FROM todos 
WHERE NAME LIKE ? || '%' AND deleted_at IS NULL
ORDER BY NAME LIMIT 5;

-- name: ListTodosWithTodayStatus :many
-- done_today: completed today. done_period: completed in the task's
-- current period (this week for a weekly task starting Monday, this month
-- for a monthly one, today for any other), which is what makes a recurring
-- task done.
SELECT t.*,
  CAST(COALESCE(h.completed, 0) AS BOOLEAN) AS done_today,
  CAST(EXISTS (
    SELECT 1 FROM todos_history p
    WHERE p.todo_id = t.id AND p.completed = 1
      AND p.date >= CASE t.recurrence
        WHEN 'weekly' THEN date('now', 'localtime', 'weekday 0', '-6 days')
        WHEN 'monthly' THEN date('now', 'localtime', 'start of month')
        ELSE date('now', 'localtime')
      END
  ) AS BOOLEAN) AS done_period
FROM todos t 
LEFT JOIN todos_history h 
ON h.todo_id = t.id AND h.date = date('now', 'localtime')
WHERE t.deleted_at IS NULL
ORDER BY t.expires_at;
