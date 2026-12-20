package main

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty uses world", in: "", want: "Hello, world!"},
		{name: "given name", in: "Gopher", want: "Hello, Gopher!"},
		{name: "only spaces uses world", in: "   ", want: "Hello, world!"}, // issue #1
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := greet(tt.in); got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
