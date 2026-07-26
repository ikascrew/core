package util

import (
	"os"
	"path/filepath"
	"testing"
)

// touch はテスト用に空ファイルを作成するヘルパー
func touch(t *testing.T, p string) {
	t.Helper()
	if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
		t.Fatalf("write file %s: %v", p, err)
	}
}

func TestSearchDirectory(t *testing.T) {
	dir := t.TempDir()

	// dir/
	//   a.txt
	//   b.mp4
	//   sub/
	//     c.mp4
	//     d.png
	touch(t, filepath.Join(dir, "a.txt"))
	touch(t, filepath.Join(dir, "b.mp4"))
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	touch(t, filepath.Join(sub, "c.mp4"))
	touch(t, filepath.Join(sub, "d.png"))

	t.Run("nil target returns all files recursively", func(t *testing.T) {
		files, err := SearchDirectory(dir, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 4 {
			t.Fatalf("want 4 files, got %d: %v", len(files), files)
		}
	})

	// 拡張子フィルタは "*.mp4"(ikasbox の -ext 形式)/ ".mp4" / "mp4" の
	// いずれでも同じ拡張子として解釈し、大文字小文字は区別しない。
	t.Run("extension filter accepts glob, dotted and bare forms", func(t *testing.T) {
		for _, ext := range []string{"*.mp4", ".mp4", "mp4", "MP4"} {
			files, err := SearchDirectory(dir, []string{ext})
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", ext, err)
			}
			if len(files) != 2 {
				t.Fatalf("want 2 files for %q (b.mp4, sub/c.mp4), got %d: %v", ext, len(files), files)
			}
		}
	})

	t.Run("multiple extensions match union", func(t *testing.T) {
		files, err := SearchDirectory(dir, []string{"*.mp4", "*.png"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 3 {
			t.Fatalf("want 3 files (b.mp4, sub/c.mp4, sub/d.png), got %d: %v", len(files), files)
		}
	})

	t.Run("no matches returns empty slice", func(t *testing.T) {
		files, err := SearchDirectory(dir, []string{"avi"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 0 {
			t.Fatalf("want 0 files, got %d: %v", len(files), files)
		}
	})

	t.Run("empty directory returns empty slice", func(t *testing.T) {
		empty := t.TempDir()
		files, err := SearchDirectory(empty, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 0 {
			t.Fatalf("want 0 files, got %d: %v", len(files), files)
		}
	})

	t.Run("nonexistent directory returns error", func(t *testing.T) {
		_, err := SearchDirectory(filepath.Join(dir, "does-not-exist"), nil)
		if err == nil {
			t.Fatal("want error for nonexistent directory")
		}
	})
}

func TestSortFiles(t *testing.T) {
	// SortFiles はパスをディレクトリ区切りで分割し、ファイル名(最後の要素)を
	// 除いたディレクトリ部分を先頭から辞書順に比較する。一方が他方の
	// ディレクトリ接頭辞である場合は、要素数が少ない(=浅い)方を先とする。
	// このため深さそのものより「同じディレクトリ配下でまとまる」ことが優先される。
	t.Run("groups by directory prefix, shallower first within a prefix", func(t *testing.T) {
		sep := string(filepath.Separator)
		files := []string{
			"b" + sep + "z.mp4",
			"a.mp4",
			"a" + sep + "y.mp4",
			"a" + sep + "sub" + sep + "x.mp4",
		}
		SortFiles(files)

		want := []string{
			"a.mp4",
			"a" + sep + "y.mp4",
			"a" + sep + "sub" + sep + "x.mp4",
			"b" + sep + "z.mp4",
		}
		for i := range want {
			if files[i] != want[i] {
				t.Fatalf("want %v, got %v", want, files)
			}
		}
	})

	t.Run("same depth sorted lexicographically", func(t *testing.T) {
		files := []string{"c.mp4", "a.mp4", "b.mp4"}
		SortFiles(files)
		want := []string{"a.mp4", "b.mp4", "c.mp4"}
		for i := range want {
			if files[i] != want[i] {
				t.Fatalf("want %v, got %v", want, files)
			}
		}
	})

	t.Run("empty slice does not panic", func(t *testing.T) {
		files := []string{}
		SortFiles(files)
		if len(files) != 0 {
			t.Fatalf("want empty slice, got %v", files)
		}
	})

	t.Run("single element is stable", func(t *testing.T) {
		files := []string{"only.mp4"}
		SortFiles(files)
		if files[0] != "only.mp4" {
			t.Fatalf("want only.mp4, got %v", files)
		}
	})
}
