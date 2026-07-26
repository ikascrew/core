package util

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"gocv.io/x/gocv"
)

// newTestMat はテスト用の合成 Mat(単色塗りつぶし)を生成する
func newTestMat(w, h int) gocv.Mat {
	m := gocv.NewMatWithSize(h, w, gocv.MatTypeCV8UC3)
	m.SetTo(gocv.NewScalar(10, 20, 30, 0))
	return m
}

func TestResizeImage(t *testing.T) {
	t.Run("resizes to half size (fixed 0.5 scale factor)", func(t *testing.T) {
		src := newTestMat(100, 80)
		defer src.Close()

		// 実装は w,h 引数を使わず fx=0.5, fy=0.5 で固定縮小する
		dst, err := ResizeImage(src, 100, 80)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer dst.Close()

		if dst.Cols() != 50 || dst.Rows() != 40 {
			t.Fatalf("want 50x40, got %dx%d", dst.Cols(), dst.Rows())
		}
	})

	t.Run("channel count is preserved", func(t *testing.T) {
		src := newTestMat(20, 20)
		defer src.Close()

		dst, err := ResizeImage(src, 20, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer dst.Close()

		if dst.Channels() != src.Channels() {
			t.Errorf("want %d channels, got %d", src.Channels(), dst.Channels())
		}
	})
}

func TestWriteImage(t *testing.T) {
	t.Run("writes a readable image file", func(t *testing.T) {
		dir := t.TempDir()
		f := filepath.Join(dir, "out.png")

		src := newTestMat(16, 12)
		defer src.Close()

		if err := WriteImage(f, src); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		info, err := os.Stat(f)
		if err != nil {
			t.Fatalf("expected file to exist: %v", err)
		}
		if info.Size() == 0 {
			t.Fatal("expected non-empty file")
		}

		read := gocv.IMRead(f, gocv.IMReadColor)
		defer read.Close()
		if read.Empty() {
			t.Fatal("expected written image to be readable back")
		}
		if read.Cols() != 16 || read.Rows() != 12 {
			t.Fatalf("want 16x12, got %dx%d", read.Cols(), read.Rows())
		}
	})
}

func TestResizeImageColorPreserved(t *testing.T) {
	src := gocv.NewMatWithSize(10, 10, gocv.MatTypeCV8UC3)
	defer src.Close()
	src.SetTo(gocv.NewScalar(0, 0, 255, 0)) // BGR: 赤

	dst, err := ResizeImage(src, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer dst.Close()

	v := dst.GetVecbAt(0, 0)
	got := color.RGBA{R: v[2], G: v[1], B: v[0]}
	want := color.RGBA{R: 255, G: 0, B: 0}
	if got != want {
		t.Errorf("want %+v, got %+v", want, got)
	}
}
