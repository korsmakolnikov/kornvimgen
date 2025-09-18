package templates

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"path/filepath"

	"github.com/korsmakolnikov/kornvimgen/pkg/folder_manager"
	"github.com/korsmakolnikov/kornvimgen/pkg/io_manager"
)

//go:embed init.lua.tmpl
var initLuaTemplate string

//go:embed packages.lua.tmpl
var packageLuaTemplate string

var templates = map[string]string{
	"initLuaTemplate":    initLuaTemplate,
	"packageLuaTemplate": packageLuaTemplate,
}

type Templetable interface {
	Parse() error
	Prepare() (io_manager.SmartIO, error)
	Execute(file io.Writer) error
}

type InitTemplate struct {
	template  string
	name      string
	ioManager io_manager.SmartIO
	fm        *folder_manager.FolderManager
	body      *template.Template
}

type PackageTemplate struct {
	template            string
	name                string
	configurationPlugin string
	ioManager           io_manager.SmartIO
	fm                  *folder_manager.FolderManager
	body                *template.Template
}

func NewInit(fm *folder_manager.FolderManager) (*InitTemplate, error) {
	initFilePath, err := fm.InitFilePath()
	if err != nil {
		return nil, err
	}

	ioManager := io_manager.NewIoManager(initFilePath)
	return &InitTemplate{
		template:  "initLuaTemplate",
		name:      "init.lua",
		fm:        fm,
		ioManager: ioManager,
	}, nil
}

func (t *InitTemplate) WithIoManager(im io_manager.SmartIO) *InitTemplate {
	t.ioManager = im
	return t
}

func (t *InitTemplate) Parse() error {
	if tmpl, ok := templates[t.template]; ok {
		tmpl, err := template.New(t.name).Parse(tmpl)
		if err != nil {
			return errors.Join(errors.New("Error creating a new template"), err)
		}

		t.body = tmpl
		return nil
	}

	return errors.New("template not present in the database")
}

func (t *InitTemplate) Prepare() (io_manager.SmartIO, error) {
	err := t.ioManager.Touch()
	if err != nil {
		return nil, err
	}

	return t.ioManager, nil
}

func (t *InitTemplate) Execute(file io.Writer) error {
	buildPath, err := t.fm.BuildPath()
	if err != nil {
		return err
	}
	InitFilePath, err := t.fm.InitFilePath()
	if err != nil {
		return err
	}

	args := struct {
		BuildName string
		BuildPath string
	}{
		BuildName: t.fm.BuildName(),
		BuildPath: buildPath,
	}
	if err := t.body.Execute(file, args); err != nil {
		return fmt.Errorf("Error while execution of %s file template failed: %+v", InitFilePath, err)
	}
	return nil
}

func NewPackage(fm *folder_manager.FolderManager) (*PackageTemplate, error) {
	packageFilePath, err := fm.PackageFilePath()
	if err != nil {
		return nil, err
	}

	upsertableFile := io_manager.NewIoManager(packageFilePath)
	return &PackageTemplate{
		template:  "packageLuaTemplate",
		name:      "packages.lua",
		fm:        fm,
		ioManager: upsertableFile,
	}, nil
}

func (t *PackageTemplate) WithIoManager(im io_manager.SmartIO) *PackageTemplate {
	t.ioManager = im
	return t
}

func (t *PackageTemplate) WithDefaultPlugin(configurationPlugin string) *PackageTemplate {
	t.configurationPlugin = configurationPlugin
	return t
}

func (t *PackageTemplate) Parse() error {
	if tmpl, ok := templates[t.template]; ok {
		tmpl, err := template.New(t.name).Parse(tmpl)
		if err != nil {
			return errors.Join(errors.New("Error creating a new template"), err)
		}

		t.body = tmpl
		return nil
	}

	return errors.New("template not present in the database")
}

func (t *PackageTemplate) Prepare() (io_manager.SmartIO, error) {
	err := t.ioManager.Touch()
	if err != nil {
		return nil, err
	}

	return t.ioManager, nil
}

func (t *PackageTemplate) Execute(file io.Writer) error {
	buildPath, err := t.fm.BuildPath()
	if err != nil {
		return err
	}
	packageFilePath, err := t.fm.PackageFilePath()
	if err != nil {
		return err
	}

	args := struct {
		BuildName           string
		BuildPath           string
		ConfigurationPlugin string
		PackageName         string
	}{
		BuildName:           t.fm.BuildName(),
		BuildPath:           buildPath,
		ConfigurationPlugin: t.configurationPlugin,
		PackageName:         filepath.Base(t.configurationPlugin),
	}
	if err := t.body.Execute(file, args); err != nil {
		return fmt.Errorf("Error while execution of %s file template failed: %+v", packageFilePath, err)
	}
	return nil
}
