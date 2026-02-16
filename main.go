package main

import (
	"log"
	"os"

	"durable-engine/engine"
	"durable-engine/examples/onboarding"
)

func main() {

	if len(os.Args) > 1 && os.Args[1] == "crash" {
		log.Fatal("💥 Simulating crash!")
	}

	store, err := engine.NewStorage("state.db")
	if err != nil {
		log.Fatal(err)
	}

	ctx := engine.NewContext("onboarding-1")

	err = onboarding.Run(ctx, store)
	if err != nil {
		log.Fatal(err)
	}
}
