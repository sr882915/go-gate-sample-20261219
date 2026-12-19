package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func buildHello(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "hello")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v: %s", err, out)
	}
	return bin
}

func TestUserFlowGreeting(t *testing.T) {
	bin := buildHello(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{}, "Hello, world!\n"},
		{[]string{"-r", "Go"}, "olleH, oG!\n"},
		{[]string{"-g", "Welcome", "Ada"}, "Welcome, Ada!\n"},
	} {
		got, err := exec.Command(bin, tc.args...).CombinedOutput()
		if err != nil || string(got) != tc.want {
			t.Fatalf("greeting %q returned %q (%v), expected %q", tc.args, got, err, tc.want)
		}
	}
	got, err := exec.Command(bin, "").CombinedOutput()
	if err == nil || string(got) != "hello: invalid name \"\"\n" {
		t.Fatalf("empty input produced %q (%v)", got, err)
	}
}
