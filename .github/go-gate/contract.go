// Go acceptance contracts. Run this trusted driver from the repository root.
// No model-provided shell command is evaluated. Only run in disposable environments.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Case struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Behavior string   `json:"behavior"`
	Args     []string `json:"args,omitempty"`
	Out      *string  `json:"stdout,omitempty"`
	Err      *string  `json:"stderr,omitempty"`
	Exit     *int     `json:"exit,omitempty"`
}
type Plan struct {
	Request string   `json:"request"`
	Surface string   `json:"surface"`
	Dir     string   `json:"dir"`
	Files   []string `json:"files"`
	Cases   []Case   `json:"cases"`
}

func must(ok bool, msg string, v ...any) {
	if !ok {
		fmt.Fprintf(os.Stderr, "Contract failed. "+msg+"\n", v...)
		os.Exit(1)
	}
}
func check(e error) {
	if e != nil {
		must(false, "%v", e)
	}
}
func safe(p string) {
	must(filepath.IsLocal(p) && filepath.Clean(p) == p && !strings.HasPrefix(p, "-") && !strings.ContainsAny(p, "\\:\n\r\t"), "invalid path %q", p)
	if p == "." {
		return
	}
	dir := ""
	for _, s := range strings.Split(p, "/") {
		must(s != "" && !strings.HasPrefix(s, ".") && s != "vendor", "unsafe path %q", p)
		dir = filepath.Join(dir, s)
		f, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		check(err)
		must(f.Mode()&os.ModeSymlink == 0, "symlink %q", dir)
	}
}
func read(p string) []byte { b, e := os.ReadFile(p); check(e); return b }
func main() {
	must(len(os.Args) == 3, "expected schema, generate, red or green and one contract path")
	mode, file := os.Args[1], os.Args[2]
	safe(file)
	must(regexp.MustCompile(`^acceptance/[A-Z][a-zA-Z0-9]{1,55}\.json$`).MatchString(file), "expected acceptance/FeatureName.json")
	slug := strings.TrimSuffix(filepath.Base(file), ".json")
	raw := read(file)
	must(len(raw) <= 65536, "maximum contract size is 64 KiB")
	var p Plan
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	check(dec.Decode(&p))
	must(dec.Decode(new(any)) == io.EOF, "multiple JSON values")
	// Reject ambiguous duplicate JSON keys, even in nested objects.
	tok := json.NewDecoder(bytes.NewReader(raw))
	var scan func()
	scan = func() {
		v, e := tok.Token()
		check(e)
		if v == json.Delim('{') {
			seen := map[string]bool{}
			for tok.More() {
				k, e := tok.Token()
				check(e)
				key := strings.ToLower(k.(string))
				must(!seen[key], "duplicate key %s", key)
				seen[key] = true
				scan()
			}
			_, e = tok.Token()
			check(e)
		}
		if v == json.Delim('[') {
			for tok.More() {
				scan()
			}
			_, e = tok.Token()
			check(e)
		}
	}
	scan()
	safe(p.Dir)
	st, e := os.Stat(p.Dir)
	check(e)
	must(st.IsDir(), "missing entry directory")
	must(len(strings.TrimSpace(p.Request)) >= 12 && len(p.Request) <= 8192, "missing request or request too long")
	must(p.Surface == "cli" || p.Surface == "api" || p.Surface == "gui" || p.Surface == "library", "unknown interface")
	must(len(p.Files) > 0 && len(p.Files) <= 100, "declare 1 to 100 production files")
	paths := map[string]bool{}
	for _, f := range p.Files {
		safe(f)
		must(!paths[f] && strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && !strings.HasPrefix(f, "acceptance/"), "invalid or duplicate production file %s", f)
		paths[f] = true
	}
	must(len(p.Cases) >= 4 && len(p.Cases) <= 64, "need 4 to 64 independently named cases")
	ids, kinds, inputs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var tests strings.Builder
	tests.WriteString("package main\nimport (\"testing\"; \"os/exec\"; \"context\"; \"time\"; \"bytes\"; \"path/filepath\")\n")
	for _, r := range p.Cases {
		must(regexp.MustCompile(`^R[1-9][0-9]{0,3}$`).MatchString(r.ID) && !ids[r.ID], "invalid or repeated ID %s", r.ID)
		ids[r.ID] = true
		must(len(strings.TrimSpace(r.Behavior)) >= 8, "missing behavior for %s", r.ID)
		must(r.Kind == "change" || r.Kind == "error" || r.Kind == "boundary" || r.Kind == "regression", "unrecognized case kind")
		kinds[r.Kind] = true
		test := "TestUserFlow" + slug + r.ID
		fmt.Printf("%s\t%s\t%s\n", r.ID, r.Kind, test)
		if p.Surface != "cli" {
			must(r.Args == nil && r.Exit == nil && r.Out == nil && r.Err == nil, "use an application-specific Go test for %s", r.ID)
			continue
		}
		must(r.Args != nil && r.Exit != nil && r.Out != nil && r.Err != nil, "CLI cases require args, exit, stdout and stderr")
		must(*r.Exit >= 0 && *r.Exit <= 125 && (r.Kind != "error" || *r.Exit != 0) && (r.Kind != "change" || *r.Exit == 0), "invalid expected exit for %s", r.ID)
		a, e := json.Marshal(r.Args)
		check(e)
		must(!inputs[string(a)], "repeated input for %s", r.ID)
		inputs[string(a)] = true
		for _, a := range r.Args {
			must(!strings.ContainsRune(a, 0), "null byte in argument")
		}
		fmt.Fprintf(&tests, `
func %s(t *testing.T){
 dir:=t.TempDir()
 bin:=filepath.Join(dir,"app")
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second)
 defer cancel()
 if b,err:=exec.CommandContext(ctx,"go","build","-o",bin,".").CombinedOutput();err!=nil{t.Fatalf("build: %%s %%v",b,err)}
 cmd:=exec.CommandContext(ctx,bin,%#v...)
 cmd.Dir=dir
 var out,diagnostic bytes.Buffer
 cmd.Stdout=&out
 cmd.Stderr=&diagnostic
 err:=cmd.Run()
 if ctx.Err()!=nil||cmd.ProcessState==nil{t.Fatalf("execution: %%v",err)}
 if cmd.ProcessState.ExitCode()!=%d||out.String()!=%q||diagnostic.String()!=%q{t.Fatalf("%s unexpected exit=%%d stdout=%%q stderr=%%q",cmd.ProcessState.ExitCode(),out.String(),diagnostic.String())}
}
`, test, r.Args, *r.Exit, *r.Out, *r.Err, r.ID)
	}
	for _, k := range []string{"change", "error", "boundary", "regression"} {
		must(kinds[k], "missing %s case", k)
	}
	if mode == "schema" {
		return
	}
	must(mode == "generate" || mode == "red" || mode == "green", "bad mode")
	if p.Surface != "cli" {
		must(mode != "generate", "non-CLI interfaces need Go tests")
		return
	}
	path := filepath.Join(p.Dir, "acceptance_"+slug+"_test.go")
	safe(path)
	source, e := format.Source([]byte(tests.String()))
	check(e)
	if mode == "generate" {
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		check(e)
		_, e = f.Write(source)
		check(e)
		check(f.Close())
		return
	}
	must(bytes.Equal(read(path), source), "test file differs from approved inputs")
	temp, e := os.MkdirTemp("", "go-contract-")
	check(e)
	defer os.RemoveAll(temp)
	bin := filepath.Join(temp, "app")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, ".")
	cmd.Dir = p.Dir
	b, e := cmd.CombinedOutput()
	must(e == nil, "build error %v %s", e, b)
	failures := 0
	for _, c := range p.Cases {
		dir := filepath.Join(temp, c.ID)
		check(os.Mkdir(dir, 0700))
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		app := exec.CommandContext(ctx, bin, c.Args...)
		app.Dir = dir
		var stdout, stderr bytes.Buffer
		app.Stdout = &stdout
		app.Stderr = &stderr
		err := app.Run()
		must(ctx.Err() == nil && app.ProcessState != nil && app.ProcessState.Exited(), "execution unavailable or crashed for %s %v", c.ID, err)
		cancel()
		code := app.ProcessState.ExitCode()
		matched := code == *c.Exit && stdout.String() == *c.Out && stderr.String() == *c.Err
		want := mode == "green" || c.Kind == "regression"
		if mode == "red" && c.Kind != "change" && c.Kind != "regression" {
			want = matched
		}
		if matched != want {
			failures++
		}
		evidence, e := json.Marshal(map[string]any{"id": c.ID, "kind": c.Kind, "phase": mode, "exit": code, "matches": matched, "expectedResult": matched == want})
		check(e)
		fmt.Println("CLI_EVIDENCE", string(evidence))
		if matched != want {
			fmt.Fprintf(os.Stderr, "%s wrong behavior: exit %d stdout %.250q stderr %.250q\n", c.ID, code, stdout.String(), stderr.String())
		}
	}
	if failures > 0 {
		os.RemoveAll(temp)
		must(false, "%d CLI requirement(s) failed", failures)
	}
}
