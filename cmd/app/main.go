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
	shout := flag.Bool("shout", false, "print the greeting in capitals")
	flag.Parse()
	fmt.Fprintln(os.Stdout, greet(*name, *shout))
}

<<<<<<< HEAD
// greet returns a greeting for name, or for "world" when name is empty.
// With shout set, the whole greeting is in capitals.
func greet(name string, shout bool) string {
	if name == "" {
=======
// greet returns a greeting for name, or for "world" when name is empty
// or only whitespace.
func greet(name string) string {
	if strings.TrimSpace(name) == "" {
>>>>>>> origin/main
		name = "world"
	}
	msg := "Hello, " + name + "!"
	if shout {
		return strings.ToUpper(msg)
	}
	return msg
}
