# Shared

Values that the backend and the frontend must agree on.

## Rules

- Only plain data and styles live here (JSON, CSS). No code.
- Go cannot import files outside its module (`app/backend`), so the backend keeps its own copy in `internal/platform/constants` and a test fails if the copy differs from `constants.json`.
- A change here needs a task that names the file, and both sides must be updated in the same task.

## Files

- `constants.json`: realtime event names and the auth and cart cookie names.
