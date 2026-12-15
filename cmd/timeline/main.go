// Command timeline builds a newest-first list and an ISO-week log from a folder of dated event files.
package main

import (
	"os"

	"github.com/behaviorengineering/timeline/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
