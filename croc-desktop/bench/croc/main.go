// Command croc is the vendored croc CLI (with adaptive chunk compression),
// built for the benchmark. The vendored tree has no main package of its own.
package main

import (
	"fmt"
	"os"

	"github.com/schollz/croc/v11/src/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
