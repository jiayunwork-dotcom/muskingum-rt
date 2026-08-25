package main

import (
	"os"

	"muskingum-rt/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
