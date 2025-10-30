package main

import (
	"fmt"
	"os"
	"code/serve"
)

func main() {
	if err := serve.Serve(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}
