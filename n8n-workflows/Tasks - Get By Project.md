# Tasks - Get By Project (n8n webhook)

Webhook: `POST /tasks/get-by-project`

Request body (unchanged):

```json
{
  "project_id": 1,
  "start_epoch": 1700000000,
  "end_epoch": 1700604800
}
```

## Updated Postgres query

The query must now also return the total recorded focus time per task as
`total_time_seconds` (sum of `end_time - start_time` over finished, non-break
sessions in the `focus` table). Break sessions (`session ILIKE '%break%'`) are
excluded because they are not time spent on the task.

```sql
SELECT
    t.*,
    COALESCE(
        SUM(EXTRACT(epoch FROM (f.end_time - f.start_time)))
            FILTER (WHERE f.end_time IS NOT NULL AND f.session NOT ILIKE '%break%'),
        0
    )::bigint AS total_time_seconds
FROM tasks t
LEFT JOIN focus f ON f.task_id = t.id
WHERE
    t.project_id = $1
  AND t.deleted_at IS NULL
GROUP BY t.id
ORDER BY t.priority DESC, t.deadline ASC;
```

Notes:
- `GROUP BY t.id` is sufficient because `id` is the primary key of `tasks`.
- `COALESCE(..., 0)` guarantees the field is always present and non-null for
  tasks with no recorded sessions.
- The `::bigint` cast is required: `EXTRACT` returns `numeric`, which n8n can
  serialize as a JSON **string** (`"3600"`) instead of a number. Casting to
  `bigint` forces a true JSON number so the TUI decodes it as `*int64`.
- Remove the `session NOT ILIKE '%break%'` condition from the `FILTER` clause
  if breaks should also count toward the total.

## Response contract

Each task object in the JSON array now includes:

```json
{
  "id": 1,
  "project_id": 1,
  "priority": 1,
  "name": "Some task",
  "completed": false,
  "description": "...",
  "deadline": "2026-12-20T23:59:59Z",
  "estimated_duration_min": 45,
  "total_time_seconds": 3600
}
```

`total_time_seconds` is consumed by pomodoro-tui's `Task.TotalTimeSeconds`
field (`json:"total_time_seconds"`). Clients running against the old webhook
simply omit the field, which the TUI renders as "unknown".
