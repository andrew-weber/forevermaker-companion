package main

import (
	"fmt"
	"os"

	"forevermaker.local/companion/internal/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
