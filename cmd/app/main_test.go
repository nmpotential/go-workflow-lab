package main

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		shout bool
		want  string
	}{
		{name: "empty uses world", in: "", want: "Hello, world!"},
		{name: "given name", in: "Gopher", want: "Hello, Gopher!"},
<<<<<<< HEAD
		{name: "shout", in: "Gopher", shout: true, want: "HELLO, GOPHER!"}, // issue #2
=======
		{name: "only spaces uses world", in: "   ", want: "Hello, world!"}, // issue #1
>>>>>>> origin/main
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := greet(tt.in, tt.shout); got != tt.want {
				t.Errorf("greet(%q, %v) = %q, want %q", tt.in, tt.shout, got, tt.want)
			}
		})
	}
}
