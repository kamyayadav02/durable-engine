package onboarding

import (
	"fmt"
	"time"

	"durable-engine/engine"
	"golang.org/x/sync/errgroup"
)

func Run(ctx *engine.Context, store *engine.Storage) error {

	// Step 1: Create record (sequential)
	engine.Step(ctx, store, "create-record", func() (string, error) {
		fmt.Println("Creating employee record...")
		time.Sleep(2 * time.Second)
		return "EMP123", nil
	})

	// Step 2 & 3: Parallel steps
	var g errgroup.Group

	g.Go(func() error {
		_, err := engine.Step(ctx, store, "provision-laptop", func() (string, error) {
			fmt.Println("Provisioning laptop...")
			time.Sleep(3 * time.Second)
			return "Laptop provisioned", nil
		})
		return err
	})

	g.Go(func() error {
		_, err := engine.Step(ctx, store, "provision-access", func() (string, error) {
			fmt.Println("Provisioning access...")
			time.Sleep(2 * time.Second)
			return "Access provisioned", nil
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return err
	}

	// Step 4: Send email (sequential)
	engine.Step(ctx, store, "send-email", func() (string, error) {
		fmt.Println("Sending welcome email...")
		return "Welcome email sent", nil
	})

	return nil
}
