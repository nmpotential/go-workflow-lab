// Command app is a tiny CLI used to practise the Go workflow.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
)

func main() {
	name := flag.String("name", "", "who to greet")
	shout := flag.Bool("shout", false, "print the greeting in capitals")
	version := flag.Bool("version", false, "print the build version and exit")
	flag.Parse()
	if *version {
		fmt.Fprintln(os.Stdout, versionString(debug.ReadBuildInfo()))
		return
	}
	fmt.Fprintln(os.Stdout, greet(*name, *shout))
}

// versionString returns the main module's version from the results of
// debug.ReadBuildInfo, or "unknown" when there is none.
func versionString(info *debug.BuildInfo, ok bool) string {
	if !ok || info == nil || info.Main.Version == "" {
		return "unknown"
	}
	return info.Main.Version
}

// greet returns a greeting for name, or for "world" when name is empty
// or only whitespace. With shout set, the whole greeting is in capitals.
func greet(name string, shout bool) string {
	if strings.TrimSpace(name) == "" {
		name = "world"
	}
	msg := "Hello, " + name + "!"
	if shout {
		return strings.ToUpper(msg)
	}
	return msg
}
