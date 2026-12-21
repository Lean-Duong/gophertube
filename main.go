// Command gophertube is a terminal YouTube client: it searches, then plays
// through mpv.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/krishnassh/gophertube/internal/cli"
	"github.com/krishnassh/gophertube/internal/services"
)

func main() {
	gophertube := cli.New()
	if err := gophertube.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
