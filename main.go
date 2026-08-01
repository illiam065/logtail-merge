// Command logtail merges timestamped lines from several log files into one
// stream ordered by time.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "logtail: nothing wired up yet")
	os.Exit(1)
}
