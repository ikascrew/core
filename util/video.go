package util

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"gocv.io/x/gocv"
)

type Video struct {
	owner *gocv.VideoCapture
	image *gocv.Mat

	name   string
	Width  int
	Height int
	FPS    float64
	FOURCC float64
	Frames int
}

func NewVideo(f string) (*Video, error) {

	width := 0
	height := 0
	fps := 0.0
	frames := 0.0
	fourcc := 0.0

	var owner *gocv.VideoCapture
	var image *gocv.Mat

	if isImage(f) {
		img := gocv.IMRead(f, gocv.IMReadColor)

		image = &img
		width = img.Cols()
		height = img.Rows()
		fps = 33.3
		frames = 320
		fourcc = 1.0
	} else {

		cap, err := gocv.VideoCaptureFile(f)
		if err != nil {
			return nil, err
		}

		owner = cap

		width = int(cap.Get(gocv.VideoCaptureFrameWidth))
		height = int(cap.Get(gocv.VideoCaptureFrameHeight))
		fps = cap.Get(gocv.VideoCaptureFPS)
		frames = cap.Get(gocv.VideoCaptureFrameCount)
		fourcc = cap.Get(gocv.VideoCaptureFOURCC)
	}

	v := &Video{
		owner:  owner,
		image:  image,
		name:   f,
		Width:  width,
		Height: height,
		FPS:    fps,
		FOURCC: fourcc,
		Frames: int(frames),
	}

	return v, nil
}

func isImage(f string) bool {

	if strings.Index(f, ".png") != -1 ||
		strings.Index(f, ".jpg") != -1 ||
		strings.Index(f, ".jpeg") != -1 {
		return true
	}

	return false
}

func (v *Video) Close() {

	if v.image != nil {
		err := v.image.Close()
		if err != nil {
			fmt.Println(err)
		}
	}

	if v.owner != nil {
		err := v.owner.Close()
		if err != nil {
			fmt.Println(err)
		}
	}
}

func (v *Video) GetImage(f float64) (*gocv.Mat, error) {

	if v.image != nil {
		return v.image, nil
	}

	if !v.owner.IsOpened() {
		return nil, fmt.Errorf("Capture Open Error")
	}

	m := gocv.NewMat()
	v.owner.Set(gocv.VideoCapturePosFrames, f)
	v.owner.Read(&m)
	return &m, nil
}

// GetGoImage はフレーム位置 f の画像を標準の image.Image で返す。
// gocv.Mat のライフサイクル(静止画は共有バッファ、動画は都度生成)を
// 内包するため、呼び出し側は gocv に依存せずフレームを扱える
func (v *Video) GetGoImage(f float64) (image.Image, error) {

	m, err := v.GetImage(f)
	if err != nil {
		return nil, err
	}

	// 静止画(v.image)は Close で解放される共有バッファなのでここでは閉じない
	if v.image == nil {
		defer m.Close()
	}

	return m.ToImage()
}

func (v *Video) String() string {
	w := bytes.NewBufferString("")
	fmt.Fprintf(w, "File   :[%s] {\n", v.name)
	fmt.Fprintf(w, "  Width  :[%d]\n", v.Width)
	fmt.Fprintf(w, "  Height :[%d]\n", v.Height)
	fmt.Fprintf(w, "  FPS    :[%f]\n", v.FPS)
	fmt.Fprintf(w, "  Frames :[%d]\n", v.Frames)
	fmt.Fprintf(w, "  FOURCC :[%f]\n", v.FOURCC)
	fmt.Fprintf(w, "}\n")
	return w.String()
}
