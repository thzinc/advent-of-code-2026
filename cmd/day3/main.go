package main

import (
	"context"
	"log"

	"github.com/thzinc/advent-of-code-2026/cmd/day3/cmd"
)

func main() {
	ctx := context.Background()
	err := cmd.RootCmd.ExecuteContext(ctx)
	if err != nil {
		log.Fatalf("failed to execute command: %s", err)
	}
}
