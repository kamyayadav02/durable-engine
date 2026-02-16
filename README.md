# Durable Execution Engine (Go)

This project implements a native Durable Execution Engine inspired by systems like Temporal, Cadence, DBOS, and Azure Durable Functions. The engine allows workflows written in standard Go to resume after crashes without re-executing completed side effects.

---

## Features

- Durable step execution with memoization  
- Crash-safe workflow resumption  
- SQLite-backed persistent state store  
- Parallel step execution using errgroup  
- Thread-safe database writes  
- Example Employee Onboarding workflow  
- CLI crash simulation  

---

## Step Primitive

```go
func Step[T any](ctx *Context, store *Storage, id string, fn func() (T, error)) (T, error)
```

## Sequence Tracking

Each Step call increments an internal logical sequence counter.  
The step key is generated as a combination of the step ID and sequence number:

```
create-record-1  
provision-laptop-2  
provision-access-3  
send-email-4  
```

This approach supports loops and conditional logic by ensuring that each step execution is uniquely identified, even if the same step ID is reused multiple times.

---

## Persistence Layer

The engine uses SQLite as the durable state store.  
The steps table stores the following fields:

```sql
steps(
  workflow_id TEXT,
  step_key TEXT,
  status TEXT,
  output TEXT
)

---

## Concurrency and Thread Safety

Parallel steps are executed using Go’s errgroup.  
All writes to the SQLite database are protected using a mutex to ensure thread safety and to avoid concurrent write issues.  
This guarantees correct behavior when multiple steps are executed concurrently.

---

## Zombie Step Handling

To prevent zombie steps (crash between execution and commit), each step is first marked as IN_PROGRESS before execution.  
If the workflow crashes and is restarted:

- Steps marked COMPLETED are skipped and their cached results are reused.  
- Steps marked IN_PROGRESS are safely re-executed.  

This ensures that workflows can be resumed safely without duplicating completed side effects.
