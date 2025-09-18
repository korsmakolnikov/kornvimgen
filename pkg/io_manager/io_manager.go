package io_manager

import (
	"io"
	"os"
	"path/filepath"
)

type SmartIO interface {
	Touch() error
	Path() string
	String() (string, error)
	io.Writer
}

type IoManager struct {
	path string
}

func NewIoManager(path string) *IoManager {
	return &IoManager{path: path}
}

func (u *IoManager) Path() string {
	return u.path
}

func (u *IoManager) Write(p []byte) (n int, err error) {
	file, err := os.OpenFile(u.path, os.O_RDWR, 0644)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	return file.Write(p)
}

func (u *IoManager) String() (string, error) {
	file, err := os.OpenFile(u.path, os.O_RDWR, 0644)
	if err != nil {
		return "", err
	}
	defer file.Close()

	r, err := io.ReadAll(file)
	return string(r), err
}

func (u *IoManager) Touch() error {
	folder := filepath.Dir(u.path)
	err := os.MkdirAll(folder, os.ModePerm)
	if err != nil {
		return err
	}

	handle, err := os.Create(u.path)
	if err != nil {
		return err
	}
	defer handle.Close()

	return nil
}
