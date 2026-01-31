// Package templates is responsible for the rendering of Nvim configuration lua templates
package templates

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"path/filepath"

	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
)

const (
	CONFIGURATION_PLUGIN_KEY = "configurationPlugin"
	BUILD_NAME_KEY           = "buildName"
)

//go:embed init.lua.tmpl
var initLuaTemplate string

//go:embed packages.lua.tmpl
var packageLuaTemplate string

var templatesDatabase = map[string]string{
	"initLuaTemplate":    initLuaTemplate,
	"packageLuaTemplate": packageLuaTemplate,
}

type Templetable interface {
	Parse() error
	Prepare(smartio.SmartIO) error
	Execute(smartio.SmartIO) error
}

type Template[T TemplatableArgs, B TemplatableArgsBuilder[T]] struct {
	argsBuilder B
	template    string
	name        string
	body        *template.Template
}

type InitTemplate struct {
	Template[InitTemplateArgs, *InitTemplateArgs]
}

type PackagesTemplate struct {
	Template[PackagesTemplateArgs, *PackagesTemplateArgs]
}

type InitTemplateArgs struct {
	BuildName string
	BuildPath string
	errors    []error
}

type PackagesTemplateArgs struct {
	BuildName           string
	BuildPath           string
	ConfigurationPlugin string
	PackageName         string
	errors              []error
}

type TemplatableArgs interface {
	InitTemplateArgs | PackagesTemplateArgs
}

type TemplatableArgsBuilder[T TemplatableArgs] interface {
	Validate(map[string]string) *T
	Build(path string) (*T, error)
}

func (a *InitTemplateArgs) Validate(args map[string]string) *InitTemplateArgs {
	buildName := args[BUILD_NAME_KEY]
	if buildName == "" {
		a.errors = append(a.errors, errors.New("buildName has to be in the template arguments"))
	} else {
		a.BuildName = buildName
	}

	return a
}

func (a *InitTemplateArgs) Build(path string) (*InitTemplateArgs, error) {
	if len(a.errors) > 0 {
		return a, errors.Join(a.errors...)
	}
	a.BuildPath = path

	return a, nil
}

func (a *PackagesTemplateArgs) Validate(args map[string]string) *PackagesTemplateArgs {
	buildName := args[BUILD_NAME_KEY]
	configurationPlugin := args[CONFIGURATION_PLUGIN_KEY]
	if buildName == "" {
		a.errors = append(a.errors, errors.New("buildName has to be in the template arguments"))
	}
	if configurationPlugin == "" {
		a.errors = append(a.errors, errors.New("configurationPlugin has to be in the template arguments"))
		return a
	}

	a.BuildName = buildName
	a.ConfigurationPlugin = configurationPlugin
	return a
}

func (a *PackagesTemplateArgs) Build(path string) (*PackagesTemplateArgs, error) {
	if len(a.errors) > 0 {
		return a, errors.Join(a.errors...)
	}
	a.BuildPath = path
	a.PackageName = filepath.Base(a.ConfigurationPlugin)

	return a, nil
}

func (t *Template[T, B]) Parse() error {
	if tmpl, ok := templatesDatabase[t.template]; ok {
		tmpl, err := template.New(t.name).Parse(tmpl)
		if err != nil {
			return errors.Join(errors.New("error creating a new template"), err)
		}

		t.body = tmpl
		return nil
	}

	return errors.New("template not present in the database")
}

func (t *Template[T, B]) Prepare(ioManager smartio.SmartIO) error {
	err := ioManager.Touch()
	if err != nil {
		return err
	}

	return nil
}

func (t *Template[T, B]) Execute(ioManager smartio.SmartIO) error {
	buildPath := ioManager.ComputeFolder()
	args, err := t.argsBuilder.Build(buildPath)
	if err != nil {
		return err
	}

	if err := t.body.Execute(ioManager, args); err != nil {
		return fmt.Errorf("error while execution of %s file template failed: %+v", ioManager.String(), err)
	}
	return nil
}

func NewInit(args map[string]string) (*InitTemplate, error) {
	argsBuilder := &InitTemplateArgs{}
	return &InitTemplate{
		Template: Template[InitTemplateArgs, *InitTemplateArgs]{
			argsBuilder: argsBuilder.Validate(args),
			template:    "initLuaTemplate",
			name:        "init.lua",
		},
	}, nil
}

func NewPackage(args map[string]string) (*PackagesTemplate, error) {
	argsBuilder := &PackagesTemplateArgs{}
	return &PackagesTemplate{
		Template: Template[PackagesTemplateArgs, *PackagesTemplateArgs]{
			argsBuilder: argsBuilder.Validate(args),
			template:    "packageLuaTemplate",
			name:        "packages.lua",
		},
	}, nil
}
