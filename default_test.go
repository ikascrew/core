package core

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func homeEnvVar() string {
	if runtime.GOOS == "windows" {
		return "USERPROFILE"
	}
	return "HOME"
}

// chdirTemp はカレントディレクトリを dir に変更し、テスト終了時に元へ戻す
func chdirTemp(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(orig); err != nil {
			t.Fatalf("restore chdir: %v", err)
		}
	})
}

func TestGetPATH(t *testing.T) {
	envVar := homeEnvVar()
	t.Setenv(envVar, filepath.FromSlash("/home/tester"))

	want := filepath.Join(filepath.FromSlash("/home/tester"), ".ikascrew")
	if got := GetPATH(); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestGetDBFile_UsesLocalFileWhenPresent(t *testing.T) {
	dir := t.TempDir()
	chdirTemp(t, dir)

	// カレントディレクトリに ikasbox.db が存在すればそちらを優先する
	if err := os.WriteFile(filepath.Join(dir, DefaultFileName), []byte("db"), 0644); err != nil {
		t.Fatalf("write local db file: %v", err)
	}

	if got := GetDBFile(); got != DefaultFileName {
		t.Errorf("want %q, got %q", DefaultFileName, got)
	}
}

func TestGetDBFile_FallsBackToHomePath(t *testing.T) {
	dir := t.TempDir()
	chdirTemp(t, dir)

	envVar := homeEnvVar()
	t.Setenv(envVar, dir)

	want := filepath.Join(GetPATH(), DefaultFileName)
	if got := GetDBFile(); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}
