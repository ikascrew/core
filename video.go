package core

type Video interface {
	// Next は次のフレームを返す。返される Frame はプラグインの内部
	// バッファであることがあり、所有権は Video 側に残る(呼び出し側は
	// Close しない。保持したい場合はコピーを取ること)
	Next() (*Frame, error)
	Wait() float64

	Set(int)
	Current() int

	Source() string

	Release() error
}
