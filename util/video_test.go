package util

import (
	"path/filepath"
	"strings"
	"testing"

	"gocv.io/x/gocv"
)

// writeTestImage は t.TempDir 配下に合成画像ファイルを書き出す
func writeTestImage(t *testing.T, dir, name string, w, h int) string {
	t.Helper()
	m := gocv.NewMatWithSize(h, w, gocv.MatTypeCV8UC3)
	defer m.Close()
	m.SetTo(gocv.NewScalar(1, 2, 3, 0))

	f := filepath.Join(dir, name)
	if ok := gocv.IMWrite(f, m); !ok {
		t.Fatalf("failed to write test image %s", f)
	}
	return f
}

func TestNewVideoFromImage(t *testing.T) {
	dir := t.TempDir()

	for _, ext := range []string{"png", "jpg", "jpeg"} {
		ext := ext
		t.Run(ext, func(t *testing.T) {
			f := writeTestImage(t, dir, "sample."+ext, 32, 24)

			v, err := NewVideo(f)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer v.Close()

			if v.Width != 32 || v.Height != 24 {
				t.Errorf("want 32x24, got %dx%d", v.Width, v.Height)
			}
			if v.FPS != 33.3 {
				t.Errorf("want fixed FPS 33.3 for image, got %f", v.FPS)
			}
			if v.Frames != 320 {
				t.Errorf("want fixed Frames 320 for image, got %d", v.Frames)
			}
		})
	}
}

func TestVideoGetImageReturnsStaticImage(t *testing.T) {
	dir := t.TempDir()
	f := writeTestImage(t, dir, "static.png", 8, 8)

	v, err := NewVideo(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer v.Close()

	m1, err := v.GetImage(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m2, err := v.GetImage(10) // 画像の場合フレーム位置は無視され同じ image が返る
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m1 != m2 {
		t.Error("want same *Mat pointer returned regardless of frame position for image source")
	}
}

func TestVideoStringContainsMetadata(t *testing.T) {
	dir := t.TempDir()
	f := writeTestImage(t, dir, "meta.png", 4, 6)

	v, err := NewVideo(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer v.Close()

	s := v.String()
	if !strings.Contains(s, f) {
		t.Errorf("want string to contain filename %q, got %q", f, s)
	}
	if !strings.Contains(s, "Width  :[4]") {
		t.Errorf("want width in string output, got %q", s)
	}
	if !strings.Contains(s, "Height :[6]") {
		t.Errorf("want height in string output, got %q", s)
	}
}

func TestNewVideoNonexistentFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "does-not-exist.mp4")

	// isImage("...mp4") は false なので VideoCaptureFile 経由になり、
	// 存在しないファイルはエラーを返すはず
	_, err := NewVideo(f)
	if err == nil {
		t.Fatal("want error for nonexistent video file")
	}
}

func TestVideoCloseIsSafeForImageSource(t *testing.T) {
	dir := t.TempDir()
	f := writeTestImage(t, dir, "close.png", 4, 4)

	v, err := NewVideo(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Close は owner が nil でも panic しないこと
	v.Close()
}
