-- name: GetYearCompletions :many
-- Every completion of one year (yyyy), newest period last, with the task's
-- name and whether it was soft-deleted since. Deleted tasks are included on
-- purpose: the year review is exactly where they still show up. Tasks the
-- parent was deleted keep the parent's name for the "Parent/Sub" path.
SELECT t.name,
    t.recurrence,
    t.is_daily,
    CAST(t.deleted_at IS NOT NULL AS BOOLEAN) AS deleted,
    COALESCE(p.name, '') AS parent_name,
    h.date,
    h.completed_at,
    h.notes
FROM todos_history h
JOIN todos t ON t.id = h.todo_id
LEFT JOIN todos p ON p.id = t.parent_id
WHERE h.completed = 1
  AND h.date >= date(sqlc.arg(year) || '-01-01')
  AND h.date <= date(sqlc.arg(year) || '-12-31')
ORDER BY h.date, h.completed_at;
