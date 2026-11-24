// Command beaver-backlog is a task tracker that lives inside the project
// it tracks.
package main

import (
	"os"

	"github.com/builtbystef/beaver-backlog/internal/cli"
)

// version is set by goreleaser through -ldflags.
var version = "dev"

func main() {
	os.Exit(cli.Execute(version))
}
