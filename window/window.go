// Package window は gocv.Window の薄いラッパ。破棄済みウィンドウへの
// 操作が cv::Exception で cgo を越えてプロセスごと落ちる、といった
// OpenCV(highgui)の罠の吸収もここで行い、上位レイヤー(server)は
// gocv に依存せずウィンドウを扱える。
package window

import (
	"github.com/ikascrew/core"

	"gocv.io/x/gocv"
)

type Window struct {
	owner *gocv.Window
}

func New(name string) (*Window, error) {
	w := &Window{
		owner: gocv.NewWindow(name),
	}
	return w, nil
}

func (w *Window) Move(x, y int) {
	w.owner.MoveWindow(x, y)
}

func (w *Window) Resize(width, height int) {
	w.owner.ResizeWindow(width, height)
}

// Show はフレームを表示する
func (w *Window) Show(f *core.Frame) {
	w.owner.IMShow(*f.Mat())
}

// WaitKey は指定ミリ秒キー入力を待ち、キーコード(なければ -1)を返す。
// highgui のイベント処理を兼ねるため、描画ループで毎回呼ぶこと
func (w *Window) WaitKey(ms int) int {
	return w.owner.WaitKey(ms)
}

// Closed はウィンドウが破棄済み(☓や Alt+F4)かを返す。
// VISIBLE プロパティは破棄済みウィンドウに問い合わせても throw しない
func (w *Window) Closed() bool {
	return w.owner.GetWindowProperty(gocv.WindowPropertyVisible) < 1
}

// IsFullscreen はフルスクリーン表示中かを返す。破棄済みウィンドウへの
// FULLSCREEN 問い合わせは cv::Exception になるため、先に生存確認する
func (w *Window) IsFullscreen() bool {
	if w.Closed() {
		return false
	}
	return w.owner.GetWindowProperty(gocv.WindowPropertyFullscreen) == float64(gocv.WindowFullscreen)
}

// ToggleFullscreen はフルスクリーン⇔ウィンドウ表示を切り替える
func (w *Window) ToggleFullscreen() {
	if w.Closed() {
		return
	}
	if w.IsFullscreen() {
		w.owner.SetWindowProperty(gocv.WindowPropertyFullscreen, gocv.WindowNormal)
	} else {
		w.owner.SetWindowProperty(gocv.WindowPropertyFullscreen, gocv.WindowFullscreen)
	}
}

// Play は Video を閉じられるまで再生する(検証用の簡易ループ)
func (w *Window) Play(v core.Video) error {

	for {
		img, err := v.Next()
		if err != nil {
			return nil
		}
		w.Show(img)

		if w.WaitKey(25) == 27 || w.Closed() {
			return nil
		}
	}
}

// Close は生存時のみウィンドウを閉じる(破棄済みウィンドウの再 Close は
// cv::Exception でプロセスごと落ちる)
func (w *Window) Close() {
	if !w.Closed() {
		w.owner.Close()
	}
}
