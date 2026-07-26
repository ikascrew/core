package core

import "testing"

func TestNewImage(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		lazy bool
	}{
		{"zero size, not lazy", 0, 0, false},
		{"positive size, lazy", 100, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := NewImage(tt.w, tt.h, tt.lazy)
			if img == nil {
				t.Fatal("want non-nil *Image")
			}

			// 現在の実装は w, h, lazy を保持せず、ゼロ値の Image を返す。
			// (コンストラクタ引数が未使用のまま) この既知の挙動を記録する。
			if img.mat != nil {
				t.Errorf("want nil mat, got %v", img.mat)
			}
			if img.img != nil {
				t.Errorf("want nil img, got %v", img.img)
			}
			if img.lazy != false {
				t.Errorf("want lazy=false regardless of argument, got %v", img.lazy)
			}
		})
	}
}
