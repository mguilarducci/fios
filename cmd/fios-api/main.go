// Command fios-api runs the fios API server.
package main

import (
	"fmt"
	"os"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, "hello, world"); err != nil {
		os.Exit(1)
	}
}
