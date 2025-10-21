// Package path is the package who deal with the path of files and directories in
// a smart way. It is used to protect the Commands from basic errors locating the
// configuration file or builds' files.
package path

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Path interface {
	Base() string
	Folder() string
	File() string
	SerializablePath
	PrintablePath
}

type PrintablePath interface {
	ComputeFolder() string
	fmt.Stringer
}

type SerializablePath interface {
	yaml.Marshaler
	yaml.Unmarshaler
}

type SmartPath struct {
	base   string
	folder string
	file   string
}

type PathBuilder struct {
	errors []error
	path   Path
}

func NewPathBuilder() *PathBuilder {
	return &PathBuilder{path: &SmartPath{}}
}

func (b *PathBuilder) FromHome() *PathBuilder {
	home, err := os.UserHomeDir()
	if err != nil {
		b.errors = append(b.errors, fmt.Errorf("cannot guess home directory %v", err))
	}
	b.path = &SmartPath{base: home}
	return b

}

func (b *PathBuilder) validate() error {
	if len(b.errors) > 0 {
		return fmt.Errorf("error %+v", errors.Join(b.errors...))
	}
	if b.path.Base() == "" {
		return fmt.Errorf("base path is missing")
	}
	return nil
}

func (b *PathBuilder) FromDir(directory string) *PathBuilder {
	b.path = &SmartPath{base: directory}
	return b
}

func (b *PathBuilder) WithSubFolder(folder string) *PathBuilder {
	b.path = &SmartPath{base: b.path.Base(), folder: folder}
	return b
}

func (b *PathBuilder) WithFile(file string) *PathBuilder {
	b.path = &SmartPath{base: b.path.Base(), folder: b.path.Folder(), file: file}
	return b
}

func (b *PathBuilder) Build() (Path, error) {
	err := b.validate()
	if err != nil {
		return nil, err
	}

	return b.path, nil
}

func NewFromFilePath(path string) (Path, error) {
	if filepath.IsLocal(path) {
		return nil, errors.New("File path must be absolute")
	}

	file := filepath.Base(path)
	folder := filepath.Base(filepath.Dir(path))
	base := filepath.Dir(filepath.Dir(path))
	return &SmartPath{
		folder: folder,
		base:   base,
		file:   file,
	}, nil
}

func NewFromDirPath(path string) (Path, error) {
	if filepath.IsLocal(path) {
		return nil, errors.New("File path must be absolute")
	}

	folder := filepath.Base(path)
	base := filepath.Dir(path)
	return &SmartPath{
		folder: folder,
		base:   base,
	}, nil
}

func (p *SmartPath) String() string {
	return filepath.Join(p.base, p.folder, p.file)
}

func (p *SmartPath) Base() string {
	return p.base
}

func (p *SmartPath) ComputeFolder() string {
	return filepath.Join(p.base, p.folder)
}

func (p *SmartPath) Folder() string {
	return p.folder
}

func (p *SmartPath) File() string {
	return p.file
}

func (p *SmartPath) MarshalYAML() (any, error) {
	kind := "file"
	if "" == p.file {
		kind = "dir"
	}
	return map[string]string{
		"path": p.String(),
		"kind": kind,
	}, nil
}

func (p *SmartPath) UnmarshalYAML(n *yaml.Node) error {
	node := struct {
		Path string `yaml:"path"`
		Kind string `yaml:"kind"`
	}{}

	if err := n.Decode(&node); err != nil {
		return err
	}

	if "dir" == node.Kind {
		tmpPath, err := NewFromDirPath(node.Path)
		if err != nil {
			return err
		}
		p.base = tmpPath.Base()
		p.folder = tmpPath.Folder()
	} else {
		// is a file
		tmpPath, err := NewFromFilePath(node.Path)
		if err != nil {
			return err
		}
		p.base = tmpPath.Base()
		p.folder = tmpPath.Folder()
		p.file = tmpPath.File()
	}

	return nil
}
