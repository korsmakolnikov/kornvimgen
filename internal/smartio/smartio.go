// Package smartio is responsible for the io operations on disc
package smartio

import (
	"fmt"
	"io"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal/path"
)

type SmartIO interface {
	Touch() error
	ComputeFolder() string
	Read() (string, error)
	io.Writer
	fmt.Stringer
}

type IoManager struct {
	path.Path
	disc DiscWrapper
}

func NewIoManager(path path.Path, discWrapper DiscWrapper) *IoManager {
	return &IoManager{path, discWrapper}
}

func (u *IoManager) Write(p []byte) (n int, err error) {
	file, err := u.disc.OpenFile(u.String(), os.O_RDWR, 0644)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	return file.Write(p)
}

func (u *IoManager) Read() (string, error) {
	file, err := u.disc.OpenFile(u.String(), os.O_RDWR, 0644)
	if err != nil {
		return "", err
	}
	defer file.Close()

	r, err := io.ReadAll(file)
	return string(r), err
}

func (u *IoManager) Touch() error {
	err := u.disc.MkdirAll(u.ComputeFolder(), os.ModePerm)
	if err != nil {
		return err
	}

	// exit gracefully if the file exists
	if f := u.disc.IsExisting(u.String()); f {
		return nil
	}

	handle, err := u.disc.Create(u.String())
	if err != nil {
		return err
	}
	defer handle.Close()

	fmt.Println("[info] creating new config file at: ", u)
	return nil
}
