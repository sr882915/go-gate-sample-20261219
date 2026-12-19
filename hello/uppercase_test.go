package main

import (
	"os/exec"
	"testing"
)

func TestUserFlowUpperCase(t *testing.T) {
	bin := buildHello(t)
	got, err := exec.Command(bin, "-upper", "Åsa").CombinedOutput()
	if err != nil || string(got) != "HELLO, ÅSA!\n" {
		t.Fatalf("uppercase returned %q (%v)", got, err)
	}
	got, err = exec.Command(bin, "-upper", "").CombinedOutput()
	if err == nil || string(got) != "hello: invalid name \"\"\n" {
		t.Fatalf("empty input produced %q (%v)", got, err)
	}
}
