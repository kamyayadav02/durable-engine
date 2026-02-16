package engine

import (
	"encoding/json"
	"fmt"
)

func Step[T any](ctx *Context, store *Storage, id string, fn func() (T, error)) (T, error) {
	// Create a unique key for this step execution
	seq := ctx.NextSeq()
	stepKey := fmt.Sprintf("%s-%d", id, seq)

	store.Lock.Lock()
	defer store.Lock.Unlock()

	// Check if this step was already completed
	var status string
	var output string

	err := store.DB.QueryRow(
		"SELECT status, output FROM steps WHERE workflow_id = ? AND step_key = ?",
		ctx.WorkflowID, stepKey,
	).Scan(&status, &output)

	if err == nil && status == "COMPLETED" {
		// Step already done → return cached result
		var result T
		_ = json.Unmarshal([]byte(output), &result)
		return result, nil
	}

	// Mark step as in-progress (zombie protection)
	_, _ = store.DB.Exec(
		"INSERT OR REPLACE INTO steps (workflow_id, step_key, status, output) VALUES (?, ?, ?, ?)",
		ctx.WorkflowID, stepKey, "IN_PROGRESS", "",
	)

	// Execute the actual function
	result, err := fn()
	if err != nil {
		return result, err
	}

	// Save result
	data, _ := json.Marshal(result)
	_, _ = store.DB.Exec(
		"UPDATE steps SET status = ?, output = ? WHERE workflow_id = ? AND step_key = ?",
		"COMPLETED", string(data), ctx.WorkflowID, stepKey,
	)

	return result, nil
}
