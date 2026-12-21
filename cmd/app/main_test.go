package main

import (
	"bytes"
	"os"
	"os/exec"
	"runtime/debug"
	"testing"
)

// runMainEnv makes the test binary run main instead of the tests, so that
// TestMainVersion can check the real program in a child process.
const runMainEnv = "APP_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestMainVersion(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The child is this same binary, so it has the same build info.
	version := versionString(debug.ReadBuildInfo()) + "\n"

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "version only", args: []string{"-version"}, want: version},
		{name: "version wins over other flags", args: []string{"-version", "-name", "Gopher", "-shout"}, want: version},
		{name: "no version flag still greets", args: []string{"-name", "Gopher"}, want: "Hello, Gopher!\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			cmd := exec.Command(exe, tt.args...)
			cmd.Env = append(os.Environ(), runMainEnv+"=1")
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("app %q: %v, stderr %q", tt.args, err, stderr.String())
			}
			if got := stdout.String(); got != tt.want {
				t.Errorf("app %q stdout = %q, want %q", tt.args, got, tt.want)
			}
			if got := stderr.String(); got != "" {
				t.Errorf("app %q stderr = %q, want empty", tt.args, got)
			}
		})
	}
}

func TestVersionString(t *testing.T) {
	withVersion := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: v}}
	}
	tests := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{name: "tagged version", info: withVersion("v1.2.3"), ok: true, want: "v1.2.3"},
		{name: "development build", info: withVersion("(devel)"), ok: true, want: "(devel)"},
		{name: "empty version", info: withVersion(""), ok: true, want: "unknown"},
		{name: "no build info", info: nil, ok: false, want: "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionString(tt.info, tt.ok); got != tt.want {
				t.Errorf("versionString(%v, %v) = %q, want %q", tt.info, tt.ok, got, tt.want)
			}
		})
	}
}

func TestGreet(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		shout bool
		want  string
	}{
		{name: "empty uses world", in: "", want: "Hello, world!"},
		{name: "given name", in: "Gopher", want: "Hello, Gopher!"},
		{name: "shout", in: "Gopher", shout: true, want: "HELLO, GOPHER!"}, // issue #2
		{name: "only spaces uses world", in: "   ", want: "Hello, world!"}, // issue #1
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := greet(tt.in, tt.shout); got != tt.want {
				t.Errorf("greet(%q, %v) = %q, want %q", tt.in, tt.shout, got, tt.want)
			}
		})
	}
}
