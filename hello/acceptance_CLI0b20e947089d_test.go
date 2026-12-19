package main

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUserFlowCLI0b20e947089dR1(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"-lower", "-g", "HELLO", "Ada"}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "hello, ada!\n" || diagnostic.String() != "" {
		t.Fatalf("R1 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR2(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"-lower", "-r", "-g", "HÉY", "Åsa"}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "yéh, aså!\n" || diagnostic.String() != "" {
		t.Fatalf("R2 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR3(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"-lower"}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "hello, world!\n" || diagnostic.String() != "" {
		t.Fatalf("R3 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR4(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"-lower", ""}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 1 || out.String() != "" || diagnostic.String() != "hello: invalid name \"\"\n" {
		t.Fatalf("R4 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR5(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "Hello, world!\n" || diagnostic.String() != "" {
		t.Fatalf("R5 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR6(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"-r", "Go"}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "olleH, oG!\n" || diagnostic.String() != "" {
		t.Fatalf("R6 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}

func TestUserFlowCLI0b20e947089dR7(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", b, err)
	}
	cmd := exec.CommandContext(ctx, bin, []string{"Ada"}...)
	cmd.Dir = dir
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil {
		t.Fatalf("execution: %v", err)
	}
	if cmd.ProcessState.ExitCode() != 0 || out.String() != "Hello, Ada!\n" || diagnostic.String() != "" {
		t.Fatalf("R7 unexpected exit=%d stdout=%q stderr=%q", cmd.ProcessState.ExitCode(), out.String(), diagnostic.String())
	}
}
