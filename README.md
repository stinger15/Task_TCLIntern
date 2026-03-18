# Task Manager API — Stability Intern Technical Test

A simple Task Manager REST API built with Go and the Fiber framework, using in-memory storage.

---

## How to Run

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/yourusername/stability.git
cd stability
go run main.go
```

Server starts on `http://localhost:3000`

---

## Issues Found

### Issue 1 — `GET /tasks/:id` returns 200 when task not found
**File:** `handlers/task_handler.go`

When a task ID does not exist, the API returned `200 OK` with an error message in the body. The HTTP status said "success" but the body said error — the client had no reliable way to detect failure.

```go
// before (bug)
return c.Status(200).JSON(fiber.Map{"error": "task not found"})
```

---

### Issue 2 — `GET /tasks/:id` ignores ID parsing error
**File:** `handlers/task_handler.go`

The error from `strconv.Atoi` was silently ignored using `_`. If the client sends `/tasks/abc`, the ID silently becomes `0` and the API searches for a task with ID 0 instead of returning a proper error.

```go
// before (bug)
id, _ := strconv.Atoi(idParam)  // error ignored!
```

---

### Issue 3 — `POST /tasks` returns 200 instead of 201
**File:** `handlers/task_handler.go`

Creating a new task returned `200 OK`. Per REST convention, successful resource creation should return `201 Created`.

```go
// before (bug)
return c.JSON(task)  // defaults to 200
```

---

### Issue 4 — `POST /tasks` has no title validation
**File:** `handlers/task_handler.go`

The API accepted requests with an empty or whitespace-only title like `{"title": ""}`, creating useless tasks with no name.

---

### Issue 5 — `POST /tasks` ID is not auto-generated
**File:** `handlers/task_handler.go` + `store/task_store.go`

`AddTask` accepted the full Task struct from the client, meaning the ID came from the request body. If the client didn't send an ID, the task would get `id: 0`. If the client sent the same ID twice, duplicate IDs would exist in the store.

```go
// before (bug)
var task models.Task
c.BodyParser(&task)   // client controls the ID!
store.AddTask(task)
```

---

### Issue 6 — `DELETE /tasks/:id` ignores ID parsing error
**File:** `handlers/task_handler.go`

Same as Issue 2 — the error from `strconv.Atoi` was ignored. Sending `/tasks/abc` would silently use ID 0 instead of returning a `400 Bad Request`.

```go
// before (bug)
id, _ := strconv.Atoi(idParam)  // error ignored!
```

---

### Issue 7 — `DELETE /tasks/:id` always returns success
**File:** `handlers/task_handler.go`

The delete handler always returned `200 OK` with `{"message": "deleted"}` — even when the task ID didn't exist. The client had no way to know if the delete actually did anything.

```go
// before (bug)
store.DeleteTask(id)
return c.JSON(fiber.Map{"message": "deleted"})  // always "deleted"
```

---

### Issue 8 — `GetTaskByID` returns pointer to loop variable
**File:** `store/task_store.go`

The function returned `&t` where `t` is a loop variable (a temporary copy). In Go, the loop variable is reused each iteration, so the returned pointer could point to unexpected or stale data.

```go
// before (bug)
for _, t := range Tasks {
    if t.ID == id {
        return &t  // unsafe: pointer to loop variable (a copy)
    }
}
```

---

### Issue 9 — `GET /tasks?done=` accepts invalid filter values
**File:** `handlers/task_handler.go`

When `done` query param was provided with an invalid value like `?done=maybe`, the API silently ignored it and returned all tasks instead of returning an error. This is misleading behaviour.

---

### Issue 10 — `main.go` ignores server startup error
**File:** `main.go`

`app.Listen(":3000")` error was not handled. If port 3000 was already in use, the server would fail to start silently with no error message.

```go
// before (bug)
app.Listen(":3000")
```

---

## Fixes Implemented

### Fix 1 — Return 404 when task not found (`handlers/task_handler.go`)
```go
// after
if task == nil {
    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "task not found",
    })
}
```

### Fix 2 — Handle ID parsing error on GET (`handlers/task_handler.go`)
```go
// after — using c.ParamsInt which handles the error properly
id, err := c.ParamsInt("id")
if err != nil {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "invalid task id",
    })
}
```

### Fix 3 — Return 201 on task creation (`handlers/task_handler.go`)
```go
// after
return c.Status(fiber.StatusCreated).JSON(task)
```

### Fix 4 — Validate title is not empty (`handlers/task_handler.go`)
```go
// after
if strings.TrimSpace(body.Title) == "" {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "title is required and cannot be empty",
    })
}
```

### Fix 5 — Auto-generate task ID in store (`store/task_store.go`)
```go
// after: AddTask only takes title, ID is assigned by the store
var nextID = 3  // starts at 3 since initial data has ID 1 and 2

func AddTask(title string) models.Task {
    task := models.Task{ID: nextID, Title: title, Done: false}
    nextID++
    Tasks = append(Tasks, task)
    return task
}
```

### Fix 6 — Handle ID parsing error on DELETE (`handlers/task_handler.go`)
```go
// after — same as Fix 2
id, err := c.ParamsInt("id")
if err != nil {
    return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "error": "invalid task id",
    })
}
```

### Fix 7 — Return 404 if task not found on delete (`handlers/task_handler.go`)
```go
// after
ok := store.DeleteTask(id)
if !ok {
    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "task not found",
    })
}
return c.SendStatus(fiber.StatusNoContent)
```

### Fix 8 — Return pointer to slice element, not loop variable (`store/task_store.go`)
```go
// after: iterate by index to get a stable pointer
for i := range Tasks {
    if Tasks[i].ID == id {
        return &Tasks[i]
    }
}
```

### Fix 9 — Validate invalid filter values (`handlers/task_handler.go`)
```go
// after
if doneParam != "" {
    if doneParam != "true" && doneParam != "false" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "done must be true or false",
        })
    }
    return c.JSON(store.GetTasksByStatus(doneParam == "true"))
}
```

### Fix 10 — Handle server startup error (`main.go`)
```go
// after
if err := app.Listen(":3000"); err != nil {
    log.Fatal(err)
}
```

---

## Improvement Added

### 1. Filter Tasks by Status (`GET /tasks?done=`)

Added optional query parameter `done` to `GET /tasks` for server-side filtering.

```
GET /tasks            → all tasks (existing behaviour unchanged)
GET /tasks?done=false → pending tasks only
GET /tasks?done=true  → completed tasks only
```

Invalid values like `?done=maybe` return `400 Bad Request`.

**`store/task_store.go`** — added `GetTasksByStatus`:
```go
func GetTasksByStatus(done bool) []models.Task {
    result := []models.Task{}
    for _, t := range Tasks {
        if t.Done == done {
            result = append(result, t)
        }
    }
    return result
}
```

**`handlers/task_handler.go`** — updated `GetTasks`:
```go
func GetTasks(c *fiber.Ctx) error {
    doneParam := c.Query("done")
    if doneParam != "" {
        if doneParam != "true" && doneParam != "false" {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "done must be true or false",
            })
        }
        return c.JSON(store.GetTasksByStatus(doneParam == "true"))
    }
    return c.JSON(store.GetAllTasks())
}
```

---

### 2. New Endpoint — Update Task (`PUT /tasks/:id`)

The original API had no way to update a task after creation. There was no endpoint to mark a task as done or rename it. This new endpoint fills that gap.

**Usage:**
```bash
# mark task as done
curl -X PUT http://localhost:3000/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"done": true}'

# rename a task
curl -X PUT http://localhost:3000/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Go (advanced)"}'

# update both at once
curl -X PUT http://localhost:3000/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Go (advanced)", "done": true}'
```

**Response:** `200 OK` with the updated task, `404` if not found, `400` if body is invalid.

**`store/task_store.go`** — added `UpdateTask`:
```go
func UpdateTask(id int, title *string, done *bool) *models.Task {
    for i := range Tasks {
        if Tasks[i].ID == id {
            if title != nil {
                Tasks[i].Title = *title
            }
            if done != nil {
                Tasks[i].Done = *done
            }
            return &Tasks[i]
        }
    }
    return nil
}
```

**`handlers/task_handler.go`** — added `UpdateTask` handler with full validation.

**`main.go`** — registered the new route:
```go
app.Put("/tasks/:id", handlers.UpdateTask)
```

---

## Full API Reference

| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| GET | `/tasks` | 200 | Get all tasks |
| GET | `/tasks?done=true\|false` | 200 / 400 | Filter tasks by status |
| GET | `/tasks/:id` | 200 / 400 / 404 | Get a single task |
| POST | `/tasks` | 201 / 400 | Create a new task |
| PUT | `/tasks/:id` | 200 / 400 / 404 | Update a task *(new)* |
| DELETE | `/tasks/:id` | 204 / 400 / 404 | Delete a task |

---

## Project Structure

```
.
├── main.go
├── go.mod
├── models/
│   └── task.go             # Task struct
├── store/
│   └── task_store.go       # In-memory store (modified)
└── handlers/
    └── task_handler.go     # HTTP handlers (modified)
```
