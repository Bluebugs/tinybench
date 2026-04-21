package tinybench

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCorrectness compiles each benchmark with both the stock Go compiler
// (reference) and the go-spmd compiler, runs both binaries with every args
// case, and fails if their stdout differs by even one byte.
//
// It is the gate for trusting BenchmarkAll numbers: a benchmark whose
// go-spmd port produces wrong output should not be benchmarked.
func TestCorrectness(t *testing.T) {
	benchnames := setup()

	var ref, spmd *Compiler
	for i := range compilers {
		switch compilers[i].Compiler {
		case "go":
			ref = &compilers[i]
		case "tinygo-spmd":
			spmd = &compilers[i]
		}
	}
	if ref == nil {
		t.Fatal("stock go compiler not found in compilers list")
	}
	if spmd == nil {
		t.Fatal("tinygo-spmd compiler not found in compilers list")
	}
	if spmd.Available != nil && !spmd.Available() {
		t.Skip("go-spmd toolchain not available; skipping correctness comparison")
	}

	probeVersion(t, ref)
	probeVersion(t, spmd)

	for _, testname := range benchnames {
		t.Run(testname, func(t *testing.T) {
			spmdDir := filepath.Join(testname, "go-spmd")
			if _, err := os.Stat(spmdDir); os.IsNotExist(err) {
				t.Skipf("no go-spmd port for %s", testname)
			}
			blocker := filepath.Join(spmdDir, "BLOCKER.md")
			if fileExists(blocker) {
				data, _ := os.ReadFile(blocker)
				firstLine := strings.SplitN(string(data), "\n", 2)[0]
				t.Skipf("go-spmd blocked: %s (see %s)", firstLine, blocker)
			}

			if out, err := compileWith(ref, ref.MakeArgs(testname)); err != nil {
				t.Fatalf("compile %s with %s failed: %v\n%s", testname, ref.Compiler, err, out)
			}
			if out, err := compileWith(spmd, spmd.MakeArgs(testname)); err != nil {
				t.Fatalf("compile %s with %s failed: %v\n%s", testname, spmd.Compiler, err, out)
			}

			cases := readArgs(t, testname)
			for _, argline := range cases {
				args := strings.Split(argline, " ")
				refOut := mustRun(t, ref.OutputBinary, args)
				spmdOut := mustRun(t, spmd.OutputBinary, args)
				if !bytes.Equal(refOut, spmdOut) {
					t.Fatalf("%s args=%q: output mismatch\n--- go (%d bytes) ---\n%s\n--- go-spmd (%d bytes) ---\n%s",
						testname, argline, len(refOut), refOut, len(spmdOut), spmdOut)
				}
			}
		})
	}
}

func mustRun(t *testing.T, binary string, args []string) []byte {
	t.Helper()
	out, err := exec.Command(binary, args...).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			t.Fatalf("running %s %v: %v\nstderr:\n%s", binary, args, err, ee.Stderr)
		}
		t.Fatalf("running %s %v: %v", binary, args, err)
	}
	return out
}

func readArgs(t *testing.T, testname string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testname, "args.txt"))
	if err != nil {
		t.Fatalf("reading %s/args.txt: %v", testname, err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	out := lines[:0]
	for _, l := range lines {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func probeVersion(t *testing.T, c *Compiler) {
	t.Helper()
	if c.Version != [3]int{} {
		return // already probed (e.g. by BenchmarkAll in same test process)
	}
	// *exec.Cmd is single-use (Output/Run can only be called once). The
	// canonical VersionCommand on the compilers slice may be reserved for
	// BenchmarkAll's later probe, so build a fresh Cmd that mirrors it.
	src := c.VersionCommand
	cmd := exec.Command(src.Path, src.Args[1:]...)
	cmd.Env = src.Env
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("version probe for %s failed: %v", c.Compiler, err)
	}
	maj, min, patch, ok := parseNextSemanticVersion(string(out))
	if !ok {
		t.Fatalf("could not parse version for %s from output:\n%s", c.Compiler, out)
	}
	c.Version = [3]int{maj, min, patch}
}
