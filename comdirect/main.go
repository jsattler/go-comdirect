package main

import (
	"os"

	"github.com/jsattler/go-comdirect/comdirect/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
