package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "craftpod: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("craftpod CLI placeholder (Phase 0)")
	return nil
}
