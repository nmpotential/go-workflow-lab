// Command app is a tiny CLI used to practise the Go workflow.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	name := flag.String("name", "", "who to greet")
	flag.Parse()
	fmt.Fprintln(os.Stdout, greet(*name))
}

// greet returns a greeting for name, or for "world" when name is empty
// or only whitespace.
func greet(name string) string {
	if strings.TrimSpace(name) == "" {
		name = "world"
	}
	return "Hello, " + name + "!"
}
