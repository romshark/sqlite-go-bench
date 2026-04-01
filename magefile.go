//go:build mage

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	sqinnRepo = "https://github.com/cvilsmeier/sqinn"
	sqinnRef  = "v2.0.3"
)

var Default = Test

// Test runs all Go integration tests using sqinn-go v2 prebuilts by default.
func Test() error {
	return runGo([]string{"test", "-v", "./..."}, nil)
}

// TestGo runs the Go tests without forcing a locally built sqinn binary.
func TestGo() error {
	return Test()
}

// TestSqinn builds sqinn from source and runs tests with SQINN_PATH set to that binary.
func TestSqinn() error {
	if err := SqinnBuild(); err != nil {
		return err
	}
	return runGo([]string{"test", "-v", "./..."}, map[string]string{
		"SQINN_PATH": mustAbs(sqinnBin()),
	})
}

// Bench runs the comparison benchmarks using sqinn-go v2 prebuilts by default.
func Bench() error {
	return runGo([]string{
		"test", "-run", "^$", "-bench", ".", "-benchmem", "./...",
	}, nil)
}

// Compare runs repeated benchmarks and compares mattn vs sqinn with benchstat.
// Override the sample count with `mage compare -count=10` and optionally
// limit the comparison with `mage compare -bench=Integrations/memory/range_query`.
func Compare(count *int, bench *string) error {
	if err := ensureGoCache(); err != nil {
		return err
	}

	benchstatPath, err := exec.LookPath("benchstat")
	if err != nil {
		return errors.New("benchstat not found on PATH; install it with `go install golang.org/x/perf/cmd/benchstat@latest`")
	}

	compareDir := filepath.Join(cacheDir(), "compare")
	if err := os.MkdirAll(compareDir, 0o755); err != nil {
		return err
	}

	rawFile := filepath.Join(compareDir, "raw.txt")
	mattnFile := ".mattn.txt"
	sqinnFile := ".sqinn.txt"

	benchCount := 6
	if count != nil {
		benchCount = *count
	}
	if benchCount < 1 {
		return fmt.Errorf("compare count must be at least 1, got %d", benchCount)
	}

	benchFilter := ""
	if bench != nil {
		benchFilter = strings.TrimSpace(*bench)
	}

	args := []string{
		"test", "-run", "^$", "-bench", compareBenchPattern(benchFilter), "-benchmem", "-count", fmt.Sprint(benchCount), "./...",
	}
	output, err := captureGo(args, nil)
	if err != nil {
		return err
	}
	if err := writeText(rawFile, output); err != nil {
		return err
	}

	mattn, sqinn := splitBenchmarkOutput(output)
	mattn = filterNormalizedBenchmarkOutput(mattn, benchFilter)
	sqinn = filterNormalizedBenchmarkOutput(sqinn, benchFilter)
	if strings.TrimSpace(mattn) == "" || strings.TrimSpace(sqinn) == "" {
		return fmt.Errorf("no benchmarks matched %q", benchFilter)
	}
	if err := writeText(mattnFile, mattn); err != nil {
		return err
	}
	if err := writeText(sqinnFile, sqinn); err != nil {
		return err
	}

	fmt.Printf("wrote raw benchmark output to %s\n", rawFile)
	fmt.Printf("wrote mattn benchmark input to %s\n", mattnFile)
	fmt.Printf("wrote sqinn benchmark input to %s\n", sqinnFile)

	return runCmd("", nil, benchstatPath, mattnFile, sqinnFile)
}

// BenchGo runs the comparison benchmarks without forcing a locally built sqinn binary.
func BenchGo() error {
	return Bench()
}

// BenchSqinn builds sqinn from source and runs benchmarks with
// SQINN_PATH set to that binary.
func BenchSqinn() error {
	if err := SqinnBuild(); err != nil {
		return err
	}
	return runGo([]string{
		"test", "-run", "^$", "-bench", "BenchmarkIntegrations", "-benchmem", "./...",
	}, map[string]string{
		"SQINN_PATH": mustAbs(sqinnBin()),
	})
}

// SqinnBuild clones and builds sqinn v2.0.3 from source,
// reusing cached artifacts when possible.
func SqinnBuild() error {
	if err := ensureSqinnSource(); err != nil {
		return err
	}

	bin := sqinnBin()
	buildStamp := sqinnBuildStamp()
	refStamp := sqinnRefStamp()

	if isExecutable(bin) && readTrimmed(buildStamp) == sqinnRef {
		fmt.Printf("using existing sqinn binary at %s built for %s\n", bin, sqinnRef)
		return nil
	}

	if isExecutable(bin) && readTrimmed(refStamp) == sqinnRef {
		binInfo, err1 := os.Stat(bin)
		refInfo, err2 := os.Stat(refStamp)
		if err1 == nil && err2 == nil && binInfo.ModTime().After(refInfo.ModTime()) {
			fmt.Printf("recording existing sqinn binary at %s for %s\n", bin, sqinnRef)
			return writeText(buildStamp, sqinnRef+"\n")
		}
	}

	src := sqinnSrcDir()
	if dirExists(filepath.Join(src, "script")) {
		if err := chmodScripts(filepath.Join(src, "script", "*.sh")); err != nil {
			return err
		}
		if err := runCmd(src, nil, "script/build.sh"); err != nil {
			return err
		}
		return writeText(buildStamp, sqinnRef+"\n")
	}

	buildSh := filepath.Join(src, "build.sh")
	if fileExists(buildSh) {
		if err := os.Chmod(buildSh, 0o755); err != nil {
			return err
		}
		cleanSh := filepath.Join(src, "clean.sh")
		if fileExists(cleanSh) {
			if err := os.Chmod(cleanSh, 0o755); err != nil {
				return err
			}
		}
		if err := runCmd(src, nil, "./build.sh"); err != nil {
			return err
		}
		return writeText(buildStamp, sqinnRef+"\n")
	}

	return fmt.Errorf("cannot find sqinn build script in %s", src)
}

// SqinnSelftest runs the self-test on the locally built sqinn binary.
func SqinnSelftest() error {
	if err := SqinnBuild(); err != nil {
		return err
	}
	return runCmd("", nil, sqinnBin(), "test")
}

func ensureSqinnSource() error {
	if err := os.MkdirAll(cacheDir(), 0o755); err != nil {
		return err
	}

	src := sqinnSrcDir()
	gitDir := filepath.Join(src, ".git")
	refStamp := sqinnRefStamp()

	if !dirExists(gitDir) {
		if err := runCmd(
			"", nil, "git", "clone", "--depth", "1", "--branch",
			sqinnRef, sqinnRepo, src,
		); err != nil {
			return err
		}
		return writeText(refStamp, sqinnRef+"\n")
	}

	if readTrimmed(refStamp) == sqinnRef {
		fmt.Printf("using existing sqinn checkout at %s pinned to %s\n", src, sqinnRef)
		return nil
	}

	tag, err := captureCmd(src, "git", "describe", "--tags", "--exact-match")
	if err == nil && strings.TrimSpace(tag) == sqinnRef {
		fmt.Printf("using existing sqinn checkout at %s on %s\n", src, sqinnRef)
		return writeText(refStamp, sqinnRef+"\n")
	}

	fmt.Printf("updating sqinn checkout at %s to %s\n", src, sqinnRef)
	if err := runCmd(
		src, nil, "git", "fetch", "--depth", "1", "origin", sqinnRef,
	); err != nil {
		return err
	}
	if err := runCmd(src, nil, "git", "checkout", "--force", "FETCH_HEAD"); err != nil {
		return err
	}
	return writeText(refStamp, sqinnRef+"\n")
}

func runGo(args []string, extraEnv map[string]string) error {
	if err := ensureGoCache(); err != nil {
		return err
	}
	return runCmd("", extraEnv, "go", args...)
}

func captureGo(args []string, extraEnv map[string]string) (string, error) {
	if err := ensureGoCache(); err != nil {
		return "", err
	}
	return captureCmdWithStdout("", extraEnv, "go", args...)
}

func runCmd(dir string, extraEnv map[string]string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = mergedEnv(extraEnv)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func captureCmd(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = mergedEnv(nil)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func captureCmdWithStdout(
	dir string, extraEnv map[string]string, name string, args ...string,
) (string, error) {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = mergedEnv(extraEnv)
	var buf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &buf)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func mergedEnv(extra map[string]string) []string {
	env := append([]string{}, os.Environ()...)
	env = append(env,
		"GOCACHE="+filepath.Join(mustWd(), ".cache", "go-build"),
		"GOTMPDIR="+filepath.Join(mustWd(), ".cache", "go-tmp"),
	)
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}

func ensureGoCache() error {
	return errors.Join(
		os.MkdirAll(filepath.Join(cacheDir(), "go-build"), 0o755),
		os.MkdirAll(filepath.Join(cacheDir(), "go-tmp"), 0o755),
	)
}

func chmodScripts(pattern string) error {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	for _, match := range matches {
		if err := os.Chmod(match, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func readTrimmed(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func writeText(filename, text string) error {
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filename, []byte(text), 0o644)
}

func splitBenchmarkOutput(output string) (string, string) {
	var mattnLines []string
	var sqinnLines []string

	for _, line := range strings.Split(output, "\n") {
		if normalized, ok := normalizeBenchmarkLine(
			line,
			[]string{"/mattn/go-sqlite3/", "/mattn_go-sqlite3/"},
		); ok {
			mattnLines = append(mattnLines, normalized)
			continue
		}
		if normalized, ok := normalizeBenchmarkLine(
			line,
			[]string{"/cvilsmeier/sqinn-go/", "/cvilsmeier_sqinn-go/"},
		); ok {
			sqinnLines = append(sqinnLines, normalized)
		}
	}

	return strings.Join(mattnLines, "\n") + "\n", strings.Join(sqinnLines, "\n") + "\n"
}

func compareBenchPattern(bench string) string {
	if bench == "" {
		return "."
	}

	trimmed := strings.TrimPrefix(bench, "Benchmark")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 3 && parts[0] == "Integrations" {
		return strings.Join([]string{
			"BenchmarkIntegrations",
			"(mattn|cvilsmeier)",
			"(go-sqlite3|sqinn-go)",
			parts[1],
			parts[2],
		}, "/")
	}

	return bench
}

func filterNormalizedBenchmarkOutput(output, bench string) string {
	if bench == "" {
		return output
	}

	prefix := "Benchmark" + strings.TrimPrefix(bench, "Benchmark")
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, prefix+"-") {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func normalizeBenchmarkLine(line string, driverMarkers []string) (string, bool) {
	if !strings.HasPrefix(line, "BenchmarkIntegrations/") {
		return "", false
	}

	for _, marker := range driverMarkers {
		if strings.Contains(line, marker) {
			return strings.Replace(line, marker, "/", 1), true
		}
	}

	return "", false
}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir()
}

func dirExists(dirname string) bool {
	info, err := os.Stat(dirname)
	return err == nil && info.IsDir()
}

func isExecutable(filename string) bool {
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

func mustAbs(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return abs
}

func mustWd() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return wd
}

func cacheDir() string {
	return filepath.Join(mustWd(), ".cache")
}

func sqinnSrcDir() string {
	return filepath.Join(cacheDir(), "sqinn")
}

func sqinnBin() string {
	return filepath.Join(sqinnSrcDir(), "bin", "sqinn")
}

func sqinnRefStamp() string {
	return filepath.Join(sqinnSrcDir(), ".sqinn-ref")
}

func sqinnBuildStamp() string {
	return filepath.Join(sqinnSrcDir(), ".sqinn-build-ref")
}
