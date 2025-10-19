package smartio

import "os"

type DiscWrapper interface {
	OpenFile(name string, flag int, perm os.FileMode) (*os.File, error)
	MkdirAll(path string, perm os.FileMode) error
	Create(name string) (*os.File, error)
	IsExisting(path string) bool
}

type Disc struct{}

func NewDisc() Disc {
	return Disc{}
}

func (d Disc) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, flag, perm)
}

func (d Disc) IsExisting(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	}

	return false
}

func (d Disc) Create(name string) (*os.File, error) {
	return os.Create(name)
}

func (d Disc) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}
