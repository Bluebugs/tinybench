package tinybench

import (
	"os"
	"os/exec"
	"path/filepath"
)

var gccLinkFlags = map[string][]string{
	"n-body":        {"-lm"}, // Math library.
	"n-body-nosqrt": {"-lm"}, // Math library.
	"spectral-norm": {"-lm"}, // Math library.
}

var gccBaseFlags = []string{
	// "-O2"=="-O=ReleaseSafe" Same reasoning as with Zig.
	// It seems serious projects compile with memory limits and safety on.
	"-O2",
	"-o", "c.bin",
}

var zigBaseFlags = []string{
	"build-exe",
	"-femit-bin=zig.bin",
	"-fno-incremental",
	// Prominent Zig projects use ReleaseSafe instead of ReleaseFast.
	// This would seem to be a more realistic measure of how zig would perform in real circumstances.
	// Also puts the compiler to the test of how well it can eliminate bounds checks.
	// https://github.com/tigerbeetle/tigerbeetle/blob/ae7f25dbd904f27498673bf2d60a51f21759cdb8/build.zig#L470
	"-O", "ReleaseSafe",
}

var goBaseFlags = []string{
	"build",
	"-o=go.bin",
}

var tinygoBaseFlags = []string{
	"build",
	"-opt=2",
	"-o=tinybin",
}

var rustBaseFlags = []string{
	"-Copt-level=2",
	"-o", "rust.bin",
}

var goSpmdBaseFlags = []string{
	"build",
	"-opt=2",
	"-llvm-features=+avx2",
	"-o=go-spmd.bin",
}

func tinybenchDir() string {
	// setup() in bench_test.go asserts the working directory is the tinybench
	// module root, so os.Getwd() is the right reference point.
	wd, _ := os.Getwd()
	return wd
}

func spmdTinyGoPath() string {
	if p := os.Getenv("TINYGO_SPMD"); p != "" {
		return p
	}
	return filepath.Join(tinybenchDir(), "..", "tinygo", "build", "tinygo")
}

func spmdGoRoot() string {
	if p := os.Getenv("GOROOT_SPMD"); p != "" {
		return p
	}
	return filepath.Join(tinybenchDir(), "..", "go")
}

func spmdAvailable() bool {
	if fi, err := os.Stat(spmdTinyGoPath()); err != nil || fi.IsDir() || fi.Mode()&0111 == 0 {
		return false
	}
	if fi, err := os.Stat(filepath.Join(spmdGoRoot(), "bin", "go")); err != nil || fi.IsDir() {
		return false
	}
	return true
}

func spmdEnv() []string {
	goBin := filepath.Join(spmdGoRoot(), "bin")
	return []string{
		"GOEXPERIMENT=spmd",
		"PATH=" + goBin + string(os.PathListSeparator) + os.Getenv("PATH"),
	}
}

func spmdVersionCmd() *exec.Cmd {
	cmd := exec.Command(spmdTinyGoPath(), "version")
	cmd.Env = append(os.Environ(), spmdEnv()...)
	return cmd
}

func spmdCompilerPath() string { return spmdTinyGoPath() }
