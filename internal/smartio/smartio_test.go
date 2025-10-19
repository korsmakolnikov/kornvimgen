package smartio

import (
	"os"
	"testing"

	"github.com/korsmakolnikov/kornvimgen/internal/path"
)

type DiscSpy struct {
	OpenFileName   string
	MkdirAllPath   string
	CreateName     string
	CreateHit      int8
	fileIsExisting bool
}

func (d *DiscSpy) Create(name string) (*os.File, error) {
	d.CreateName = name
	d.CreateHit++
	return &os.File{}, nil
}

func (d *DiscSpy) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	d.OpenFileName = name
	return &os.File{}, nil
}

func (d *DiscSpy) MkdirAll(path string, perm os.FileMode) error {
	d.MkdirAllPath = path
	return nil
}

func (d *DiscSpy) IsExisting(path string) bool {
	return d.fileIsExisting
}

func TestIoManager_Touch(t *testing.T) {
	discWrapper := DiscSpy{}
	wantedFilePath := "/home/user/.config/korn/file"
	path, _ := path.NewFromFilePath(wantedFilePath)
	ioManager := NewIoManager(path, &discWrapper)
	result := ioManager.String()
	if result != wantedFilePath {
		t.Fatalf("%s differs from %s", result, wantedFilePath)
	}

	err := ioManager.Touch()
	if err != nil {
		t.Fatalf("Touch ended with error %v", err)
	}

	if discWrapper.CreateName != wantedFilePath {
		t.Fatalf("the file hasn't been created at the wanted path: %s differs from %s", discWrapper.CreateName, wantedFilePath)
	}
}

func TestSmartIO_the_directory_is_created_at_the_path_of_the_file(t *testing.T) {
	discWrapper := DiscSpy{}
	wantedFilePath := "/home/user/.config/korn/file"
	path, _ := path.NewFromFilePath(wantedFilePath)
	ioManager := NewIoManager(path, &discWrapper)
	err := ioManager.Touch()
	if err != nil {
		t.Fatalf("Touch ended with error %v", err)
	}

	if discWrapper.MkdirAllPath != "/home/user/.config/korn" {
		t.Fatalf("the folder %s has not been created or it doesn't match the target of path, %s", discWrapper.MkdirAllPath, wantedFilePath)
	}
}

func TestSmartIO_skip_the_file_creation_if_it_exists(t *testing.T) {
	discWrapper := DiscSpy{fileIsExisting: true}
	wantedFilePath := "/home/user/.config/korn/file"
	path, _ := path.NewFromFilePath(wantedFilePath)
	ioManager := NewIoManager(path, &discWrapper)
	err := ioManager.Touch()
	if err != nil {
		t.Fatalf("Touch ended with error %v", err)
	}

	if discWrapper.CreateHit != 0 {
		t.Fatalf("the file has been truncated during the creation but this is not supposed to be")
	}
}
