package main

import "testing"

func TestIsAlmaModule(t *testing.T) {
	for in, want := range map[string]bool{
		"module suzuka/apps/desktop\n\ngo 1.27.3\n":       true,
		"module suzuka/apps/desktop\r\n\r\ngo 1.27.3\r\n": true,
		"module suzuka/apps/desktop/x\n":                  false,
		"module github.com/egoist/mygo\n":                                   false,
	} {
		if got := isAlmaModule(in); got != want {
			t.Errorf("isAlmaModule(%q) = %v, want %v", in, got, want)
		}
	}
}
