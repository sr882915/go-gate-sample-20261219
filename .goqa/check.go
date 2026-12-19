// Go QA v8. Invoke from a trusted application root with bash .goqa/run.sh.
// Only the standard library is needed by the verifier itself.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Flow struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Module  string   `json:"module"`
	Package string   `json:"package"`
	Test    string   `json:"test"`
	Covers  []string `json:"covers"`
	Expect  string   `json:"expect"`
}
type Plan struct {
	Cases []Flow `json:"cases"`
}
type Report struct {
	State   string   `json:"state"`
	Mode    string   `json:"mode"`
	Head    string   `json:"head"`
	Base    string   `json:"base"`
	Digest  string   `json:"digest"`
	Modules []string `json:"modules"`
	Unit    int      `json:"unit_passes"`
	Passed  []string `json:"passed_cases"`
	Reason  string   `json:"reason,omitempty"`
}

var (
	root, snapshot, temp string
	ctx                  context.Context
	info                 Report
	files                []string
	work                 = map[string]string{}
	ident                = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	importName           = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+._~/-]*$`)
	testName             = regexp.MustCompile(`^Test[A-Z0-9_][A-Za-z0-9_]*$`)
)

func fail(format string, a ...any) { panic(fmt.Errorf(format, a...)) }
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func require(ok bool, format string, a ...any) {
	if !ok {
		fail(format, a...)
	}
}
func logf(s string, a ...any) { fmt.Fprintf(os.Stderr, s+"\n", a...) }
func command(dir, w string, argv ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, argv[0], argv[1:]...)
	c.Dir = dir
	// Withhold CI command-file paths and common publishing credentials from
	// child processes. This is hygiene only, not isolation from the host.
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "GITHUB_") || strings.HasPrefix(name, "ACTIONS_") || strings.HasPrefix(name, "RUNNER_") || name == "GH_TOKEN" || name == "GH_ENTERPRISE_TOKEN" || name == "PWD" {
			continue
		}
		c.Env = append(c.Env, entry)
	}
	c.Env = append(c.Env, "PWD="+dir, "GOWORK="+w, "GOFLAGS=", "GOTOOLCHAIN=local", "GOENV=off", "GIT_TERMINAL_PROMPT=0")
	c.Stderr = os.Stderr
	c.WaitDelay = 5 * time.Second
	return c
}
func git(args ...string) []byte {
	b, e := command(root, "off", append([]string{"git"}, args...)...).Output()
	if e != nil {
		fail("git %v: %v", args, e)
	}
	return b
}
func rev() string { return strings.TrimSpace(string(git("rev-parse", "--verify", "HEAD"))) }
func paths(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	require(b[len(b)-1] == 0, "missing NUL path delimiter")
	return strings.Split(string(b[:len(b)-1]), "\x00")
}
func exists(p string) bool {
	_, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return false
	}
	must(e)
	return true
}
func hasPart(p, s string) bool { return strings.Contains("/"+p+"/", "/"+s+"/") }

// Copy exactly the candidate Git sees. No Git metadata or ignored caches enter the snapshot.
func fingerprint(dir string, names []string, dest string) string {
	h := sha256.New()
	for _, p := range names {
		require(filepath.IsLocal(p) && filepath.Clean(p) == p, "invalid source path %q", p)
		name := filepath.Join(dir, p)
		s, e := os.Lstat(name)
		must(e)
		require(s.Mode().IsRegular(), "unsupported symlink or submodule %q", p)
		fmt.Fprintf(h, "%d:%s:%d:%d:", len(p), p, s.Mode()&0100, s.Size())
		in, e := os.Open(name)
		must(e)
		var sink io.Writer = h
		var out *os.File
		if dest != "" {
			target := filepath.Join(dest, p)
			must(os.MkdirAll(filepath.Dir(target), 0700))
			out, e = os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|s.Mode()&0100)
			must(e)
			sink = io.MultiWriter(h, out)
		}
		n, e := io.Copy(sink, in)
		must(e)
		must(in.Close())
		if out != nil {
			must(out.Close())
		}
		require(n == s.Size(), "file changed while reading %q", p)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func inventory() []string {
	require(len(git("ls-files", "-u", "-z")) == 0, "resolve merge conflicts first")
	for _, line := range paths(git("ls-files", "-v", "-z")) {
		require(strings.HasPrefix(line, "H "), "sparse or assume-unchanged index entries are unsupported")
	}
	seen := map[string]bool{}
	dirs := map[string]bool{}
	var list []string
	for _, p := range paths(git("ls-files", "-z", "--cached", "--others", "--exclude-standard")) {
		require(filepath.IsLocal(p) && filepath.Clean(p) == p, "invalid path in Git index")
		if seen[p] {
			continue
		}
		seen[p] = true
		for parent := filepath.Dir(p); parent != "."; parent = filepath.Dir(parent) {
			if dirs[parent] {
				break
			}
			if !exists(parent) {
				continue
			}
			s, e := os.Lstat(parent)
			must(e)
			require(s.IsDir(), "non-directory parent %q", parent)
			dirs[parent] = true
		}
		if !exists(p) {
			continue
		}
		list = append(list, p)
	}
	sort.Strings(list)
	return list
}
func copied() []string {
	var list []string
	must(filepath.WalkDir(snapshot, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(snapshot, p)
		if e != nil {
			return e
		}
		list = append(list, rel)
		return nil
	}))
	sort.Strings(list)
	return list
}
func baseline(p string) []byte {
	if len(git("ls-tree", "-z", info.Base, "--", ":(literal)"+p)) == 0 {
		return nil
	}
	return git("show", info.Base+":"+p)
}

// encoding/json normally takes the last duplicated field. Reject ambiguous inputs first.
func unique(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON nested too deeply")
	}
	t, e := d.Token()
	if e != nil {
		return e
	}
	mark, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	keys := map[string]bool{}
	for d.More() {
		if mark == '{' {
			v, e := d.Token()
			if e != nil {
				return e
			}
			name, ok := v.(string)
			if !ok {
				return errors.New("invalid field name")
			}
			key := strings.ToLower(name)
			if keys[key] {
				return fmt.Errorf("duplicate field %q", name)
			}
			keys[key] = true
		}
		if e := unique(d, depth+1); e != nil {
			return e
		}
	}
	_, e = d.Token()
	return e
}

func readPlan(b []byte) Plan {
	must(unique(json.NewDecoder(bytes.NewReader(b)), 0))
	var p Plan
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	must(d.Decode(&p))
	require(d.Decode(new(any)) == io.EOF, "trailing plan data")
	require(len(p.Cases) > 0, "no business cases configured in .goqa/flows.json")
	return p
}
func goCmd(m string, argv ...string) *exec.Cmd {
	w := work[m]
	if w == "" {
		w = "off"
	}
	logf("[%s] go %s", m, strings.Join(argv, " "))
	return command(filepath.Join(snapshot, m), w, append([]string{"go"}, argv...)...)
}
func discover() {
	for _, p := range files {
		if filepath.Base(p) == "go.mod" && !hasPart(p, "vendor") && !hasPart(p, "testdata") && !hasPart(p, ".goqa") {
			info.Modules = append(info.Modules, filepath.Dir(p))
		}
	}
	require(len(info.Modules) > 0, "no Go modules found")
	sort.Strings(info.Modules)
	for _, m := range info.Modules {
		work[m] = "off"
		for d := m; ; d = filepath.Dir(d) {
			w := filepath.Join(snapshot, d, "go.work")
			if exists(w) {
				var cfg struct {
					Use     []struct{ DiskPath string }
					Replace []struct {
						New struct{ Path, Version string }
					}
				}
				b, e := command(filepath.Dir(w), "off", "go", "work", "edit", "-json", w).Output()
				must(e)
				must(json.Unmarshal(b, &cfg))
				for _, u := range cfg.Use {
					path := inside(filepath.Dir(w), u.DiskPath)
					require(exists(filepath.Join(path, "go.mod")), "missing workspace module %s", u.DiskPath)
					if path == filepath.Join(snapshot, m) {
						work[m] = w
					}
				}
				for _, r := range cfg.Replace {
					if r.New.Version == "" {
						inside(filepath.Dir(w), r.New.Path)
					}
				}
				break
			}
			if d == "." {
				break
			}
		}
		md, e := command(filepath.Join(snapshot, m), "off", "go", "mod", "edit", "-json").Output()
		must(e)
		var module struct {
			Replace []struct {
				New struct{ Path, Version string }
			}
		}
		must(json.Unmarshal(md, &module))
		for _, r := range module.Replace {
			if r.New.Version == "" {
				inside(filepath.Join(snapshot, m), r.New.Path)
			}
		}
		b, e := goCmd(m, "list", "./...").Output()
		must(e)
		require(len(bytes.TrimSpace(b)) > 0, "module %q contains no buildable packages", m)
	}
}
func inside(dir, p string) string {
	require(!filepath.IsAbs(p), "absolute local module/workspace paths unsupported")
	full := filepath.Join(dir, p)
	rel, e := filepath.Rel(snapshot, full)
	must(e)
	require(filepath.IsLocal(rel), "module/workspace path outside candidate %q", p)
	return full
}
func quality() {
	for _, m := range info.Modules {
		for _, args := range [][]string{{"build", "-o", os.DevNull, "./..."}, {"vet", "./..."}} {
			c := goCmd(m, args...)
			c.Stdout = os.Stderr
			must(c.Run())
		}
		info.Unit += runTests(m, nil)
	}
	require(info.Unit > 0, "no ordinary tests passed across the repository")
}

// Test identity is the module, full package import path and top-level function.
func key(f Flow) string { return f.Module + "|" + f.Package + "|" + f.Test }
func validate(plan Plan) map[string][]Flow {
	kinds := map[string]bool{"happy": false, "error": false, "boundary": false, "regression": false}
	by := map[string][]Flow{}
	ids := map[string]Flow{}
	names := map[string]bool{}
	for _, f := range plan.Cases {
		_, valid := kinds[f.Kind]
		require(valid && ident.MatchString(f.ID) && len(strings.TrimSpace(f.Expect)) >= 10, "invalid case %q, kind or expectation", f.ID)
		_, dupe := ids[f.ID]
		require(!dupe && !names[key(f)], "duplicate case ID or test %s", f.ID)
		require(work[f.Module] != "" && importName.MatchString(f.Package) && filepath.Clean(f.Package) == f.Package && testName.MatchString(f.Test), "invalid module, package or test for %s", f.ID)
		require(len(f.Covers) > 0, "no modules covered by %s", f.ID)
		for _, m := range f.Covers {
			require(work[m] != "", "unknown covered module %q", m)
		}
		ids[f.ID] = f
		names[key(f)] = true
		kinds[f.Kind] = true
		by[f.Module] = append(by[f.Module], f)
	}
	for k, v := range kinds {
		require(v, "missing %s case", k)
	}
	if b := baseline(".goqa/flows.json"); b != nil {
		for _, old := range readPlan(b).Cases {
			f, ok := ids[old.ID]
			require(ok && key(f) == key(old) && f.Kind == old.Kind, "case removed or rebound: %s", old.ID)
			for _, m := range old.Covers {
				found := false
				for _, s := range f.Covers {
					if s == m {
						found = true
					}
				}
				require(found, "case %s dropped coverage of %s", old.ID, m)
			}
		}
	}
	return by
}
func owner(path string) string {
	for d := filepath.Dir(path); ; d = filepath.Dir(d) {
		if _, ok := work[d]; ok {
			return d
		}
		if d == "." {
			break
		}
	}
	return ""
}
func changedModules() map[string]bool {
	changed := paths(git("diff", "--no-renames", "--name-only", "-z", info.Base, "--"))
	changed = append(changed, paths(git("ls-files", "--others", "--exclude-standard", "-z"))...)
	needed := map[string]bool{}
	for _, p := range changed {
		if hasPart(p, ".goqa") || hasPart(p, "vendor") || hasPart(p, "testdata") {
			continue
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			continue
		}
		m := owner(p)
		require(m != "", "changed Go code not mapped to a module: %s", p)
		needed[m] = true
	}
	return needed
}
func declaration(path string, src []byte, name string) []byte {
	if len(src) == 0 {
		return nil
	}
	set := token.NewFileSet()
	f, e := parser.ParseFile(set, path, src, 0)
	must(e)
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name && fn.Body != nil && len(fn.Body.List) > 0 {
			return src[set.PositionFor(fn.Pos(), false).Offset:set.PositionFor(fn.End(), false).Offset]
		}
	}
	return nil
}

// Locate actual build-selected Go test files and compare the body with the base.
// Reviewers still have to judge whether an assertion is meaningful.
func coverage(group map[string][]Flow) {
	needed := changedModules()
	type meta struct {
		Dir, ImportPath           string
		TestGoFiles, XTestGoFiles []string
	}
	previous := map[string][]byte{}
	for _, m := range info.Modules {
		if len(group[m]) == 0 {
			continue
		}
		packages := map[string]meta{}
		args := []string{"list", "-tags=integration", "-json"}
		for _, f := range group[m] {
			if _, ok := packages[f.Package]; !ok {
				packages[f.Package] = meta{}
				args = append(args, f.Package)
			}
		}
		b, e := goCmd(m, args...).Output()
		must(e)
		decoder := json.NewDecoder(bytes.NewReader(b))
		for {
			var p meta
			e := decoder.Decode(&p)
			if e == io.EOF {
				break
			}
			must(e)
			rel, e := filepath.Rel(snapshot, p.Dir)
			must(e)
			require(filepath.IsLocal(rel) && owner(filepath.Join(rel, "_")) == m, "test package outside module %s", m)
			packages[p.ImportPath] = p
		}
		for _, f := range group[m] {
			p := packages[f.Package]
			found := false
			for _, file := range append(p.TestGoFiles, p.XTestGoFiles...) {
				name, e := filepath.Rel(snapshot, filepath.Join(p.Dir, file))
				must(e)
				contents, e := os.ReadFile(filepath.Join(snapshot, name))
				must(e)
				if !bytes.Contains(contents, []byte(f.Test)) {
					continue
				}
				fn := declaration(name, contents, f.Test)
				if len(fn) == 0 {
					continue
				}
				require(!found, "ambiguous test %s", f.Test)
				found = true
				if len(needed) > 0 {
					if _, ok := previous[name]; !ok {
						previous[name] = baseline(name)
					}
					if !bytes.Equal(fn, declaration(name, previous[name], f.Test)) {
						for _, covered := range f.Covers {
							delete(needed, covered)
						}
					}
				}
			}
			require(found, "missing or empty test %s for %s", f.Test, f.ID)
		}
	}
	for m := range needed {
		fail("changed production module %q needs a new or updated mapped integration test", m)
	}
}
func runTests(m string, cases []Flow) int {
	type event struct{ Action, Package, Test, Output string }
	type count struct {
		started, passed int
		bad             bool
	}
	names := map[string]*count{}
	pkgOK := map[string]bool{}
	args := []string{"test", "-race", "-count=1", "-timeout=15m", "-json"}
	if cases == nil {
		args = append(args, "./...")
	} else {
		var pattern, pkgs []string
		for _, f := range cases {
			names[f.Package+"/"+f.Test] = &count{}
			pattern = append(pattern, f.Test)
			if _, ok := pkgOK[f.Package]; !ok {
				pkgOK[f.Package] = false
				pkgs = append(pkgs, f.Package)
			}
		}
		args = append(args, "-tags=integration", "-run", "^("+strings.Join(pattern, "|")+")$")
		args = append(args, pkgs...)
	}
	c := goCmd(m, args...)
	out, e := c.StdoutPipe()
	must(e)
	must(c.Start())
	done := false
	defer func() {
		if !done {
			_ = c.Process.Kill()
			_ = c.Wait()
		}
	}()
	stream := json.NewDecoder(out)
	total := 0
	tail := ""
	for {
		var ev event
		e = stream.Decode(&ev)
		if e == io.EOF {
			break
		}
		must(e)
		if ev.Output != "" {
			tail += ev.Output
			if len(tail) > 6000 {
				tail = tail[len(tail)-6000:]
			}
		}
		if ev.Test == "" {
			if ev.Action == "pass" {
				pkgOK[ev.Package] = true
			}
			continue
		}
		top, _, sub := strings.Cut(ev.Test, "/")
		if !sub && ev.Action == "pass" {
			total++
		}
		if n := names[ev.Package+"/"+top]; n != nil {
			if ev.Action == "skip" || ev.Action == "fail" {
				n.bad = true
			}
			if !sub {
				switch ev.Action {
				case "run":
					n.started++
				case "pass":
					n.passed++
				}
			}
		}
	}
	e = c.Wait()
	done = true
	if e != nil {
		// Quote output to avoid interpreting application output as workflow commands.
		logf("Go test tail %q", tail)
		fail("go test in %q: %v", m, e)
	}
	for _, f := range cases {
		n := names[f.Package+"/"+f.Test]
		require(n.started == 1 && n.passed == 1 && !n.bad && pkgOK[f.Package], "missing, repeated or skipped test/subtest for %s", f.ID)
		logf("PASS %s %s.%s", f.ID, f.Package, f.Test)
		info.Passed = append(info.Passed, f.ID)
	}
	return total
}
func integration() {
	b, e := os.ReadFile(filepath.Join(snapshot, ".goqa", "flows.json"))
	must(e)
	by := validate(readPlan(b))
	coverage(by)
	for _, m := range info.Modules {
		if len(by[m]) > 0 {
			runTests(m, by[m])
		}
	}
}
func execute() {
	var e error
	root, e = os.Getwd()
	must(e)
	require(strings.TrimSpace(string(git("rev-parse", "--show-toplevel"))) == root, "run in repository root")
	info.Head = rev()
	require(len(os.Args) >= 2 && len(os.Args) <= 3, "usage: all|quality|integration|status [base SHA]")
	info.Mode = os.Args[1]
	files = inventory()
	if info.Mode == "status" {
		require(len(os.Args) == 3, "status needs a report path")
		b, e := os.ReadFile(os.Args[2])
		must(e)
		var past Report
		must(json.Unmarshal(b, &past))
		require(past.Head == info.Head && past.Digest == fingerprint(root, files, ""), "stale or incomplete report")
		require(past.Mode == "all" && past.State == "PASS" && len(past.Passed) >= 4 && past.Unit > 0, "latest run did not pass")
		info = past
		return
	}
	require(info.Mode == "all" || info.Mode == "quality" || info.Mode == "integration", "unknown job")
	info.Base = info.Head
	if len(os.Args) == 3 {
		info.Base = os.Args[2]
	}
	require(regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$").MatchString(info.Base), "invalid base SHA")
	git("merge-base", "--is-ancestor", info.Base, info.Head)
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		require(info.Head == os.Getenv("GITHUB_SHA") && info.Base != info.Head, "missing or wrong GitHub revision")
		require(len(git("status", "--porcelain=v1", "-z", "--untracked-files=all")) == 0, "dirty GitHub checkout")
	}
	temp, e = os.MkdirTemp("", "goqa-*")
	must(e)
	defer os.RemoveAll(temp)
	snapshot = filepath.Join(temp, "source")
	must(os.Mkdir(snapshot, 0700))
	info.Digest = fingerprint(root, files, snapshot)
	discover()
	if info.Mode != "integration" {
		quality()
	}
	if info.Mode != "quality" {
		integration()
	}
	require(info.Head == rev() && info.Digest == fingerprint(root, inventory(), ""), "working tree changed during verification")
	require(info.Digest == fingerprint(snapshot, copied(), ""), "tests or Go commands modified the snapshot")
	info.State = "PASS"
}
func run() (passed bool) {
	info.State = "FAIL"
	defer func() {
		if p := recover(); p != nil {
			info.Reason = fmt.Sprint(p)
			logf("FAIL %s", info.Reason)
		}
	}()
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 75*time.Minute)
	defer cancel()
	execute()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		info.State = "FAIL"
		fail("verification timeout")
	}
	return true
}
func main() {
	ok := run()
	if json.NewEncoder(os.Stdout).Encode(info) != nil || !ok {
		os.Exit(1)
	}
}
