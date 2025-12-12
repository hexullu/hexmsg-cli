package main

import (
	"os"

	"github.com/hexullu/hexmsg/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

