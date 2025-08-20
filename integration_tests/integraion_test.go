//go:build integration
// +build integration

package integration_tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const binName = "gosort"

func buildBinary(t *testing.T) string {
	t.Helper()
	binPath := filepath.Join(t.TempDir(), binName)
	cmd := exec.Command("go", "build", "-o", binPath, "../cmd/gosort")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v\n%s", err, string(out))
	}
	return binPath
}

func runCmd(t *testing.T, bin string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("command failed: %v\nOutput:\n%s", err, out.String())
	}
	return strings.TrimRight(out.String(), "\n")
}

func TestSortSimple(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "./test_files/simple.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/simple.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortNumeric(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-n", "./test_files/nums.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/nums.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortByColumn(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-k", "2", "./test_files/table.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/table.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortByMonths(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-M", "./test_files/months.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/months.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortHumanSizes(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-h", "./test_files/humansizes.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/humansizes.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortReversed(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-r", "./test_files/reverse.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/reverse.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortUnique(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-u", "./test_files/unique.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/unique.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortCheck(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-c", "./test_files/check.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/check.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSortIgnoreTrailingBlanks(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-b", "./test_files/blanks.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/blanks.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestIncompatibleFlags(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-Mnh")
	expected := "флаги -M, -h, -n несовместимы"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestMultipleFlags(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-nr", "./test_files/multipleFlags.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/multipleFlags.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestMultipleFlags2(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-k", "3", "-n", "./test_files/multipleFlags2.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/multipleFlags2.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestMultipleFlagsWrongColumn(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-k", "2", "-n", "./test_files/multipleFlagsWrongColumn.txt")
	expected := strings.TrimRight(readFile(t, "./expected_files/multipleFlagsWrongColumn.txt"), "\n")
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file %s: %v", path, err)
	}
	return string(data)
}
