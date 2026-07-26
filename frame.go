package core

import (
	"image"

	"gocv.io/x/gocv"
)

// Frame は描画パイプラインを流れる1フレーム。gocv.Mat を1枚包むだけの
// 薄いラッパで、ピクセルデータのコピーや形式変換は一切行わない
// (描画ループの性能を変えないための設計)。gocv を直接使ってよいのは
// core と plugin だけで、server などの上位レイヤーはこの型を通して
// フレームを扱う。
type Frame struct {
	mat gocv.Mat
}

// NewFrame は w x h の BGR(8UC3)バッファを持つ Frame を確保する
func NewFrame(w, h int) *Frame {
	return &Frame{mat: gocv.NewMatWithSize(h, w, gocv.MatTypeCV8UC3)}
}

// WrapMat は既存の Mat を Frame として包む。所有権は Frame に移り、
// 解放は Frame.Close で行うこと(plugin が自前で確保・描画した
// バッファを core.Video として返すときに使う)
func WrapMat(m gocv.Mat) *Frame {
	return &Frame{mat: m}
}

// Mat は内包する Mat を返すエスケープハッチ。gocv で直接描画・読み出し
// する core / plugin 内部専用で、上位レイヤーからは使わないこと
func (f *Frame) Mat() *gocv.Mat {
	return &f.mat
}

func (f *Frame) Cols() int {
	return f.mat.Cols()
}

func (f *Frame) Rows() int {
	return f.mat.Rows()
}

func (f *Frame) Empty() bool {
	return f.mat.Empty()
}

// Fill はフレーム全体を単色(BGR)で塗りつぶす
func (f *Frame) Fill(b, g, r uint8) {
	f.mat.SetTo(gocv.NewScalar(float64(b), float64(g), float64(r), 0))
}

// Mean はチャネルごとの平均値を返す(診断・テスト用)
func (f *Frame) Mean() [4]float64 {
	m := f.mat.Mean()
	return [4]float64{m.Val1, m.Val2, m.Val3, m.Val4}
}

// ToImage は標準の image.Image へ変換する(全ピクセルコピー)。
// サムネイル生成など非リアルタイム用途専用で、描画ループでは使わないこと
func (f *Frame) ToImage() (image.Image, error) {
	return f.mat.ToImage()
}

func (f *Frame) Close() error {
	return f.mat.Close()
}

// AddWeighted は dst = a*alpha + b*beta + gamma の合成を行う。
// a と b のサイズが異なる場合 cv::Exception でプロセスごと落ちるため、
// 呼び出し側でサイズを確認すること
func AddWeighted(a *Frame, alpha float64, b *Frame, beta float64, gamma float64, dst *Frame) {
	gocv.AddWeighted(a.mat, alpha, b.mat, beta, gamma, &dst.mat)
}
