package main

import (
	"os"

	"github.com/krhubert/goclean/tools/migrate/cmd"
)

func main() {
	if err := cmd.New().Execute(); err != nil {
		os.Exit(1)
	}
}
