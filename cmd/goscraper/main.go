package main

import (
	"fmt"
	"os"

	"github.com/j75689/goscraper/cmd/goscraper/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
