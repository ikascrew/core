package core

type Transition interface {
	Set(v interface{}) error
	Next(Video, Video, *Frame) error
}
