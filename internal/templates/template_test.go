package templates

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
)

type ioManagerSpy struct {
	path    path.Path
	Counter int
	buf     bytes.Buffer
}

func (u *ioManagerSpy) Touch() error {
	u.Counter++
	return nil
}

func (u *ioManagerSpy) Read() (string, error) {
	return u.buf.String(), nil
}

func (u *ioManagerSpy) count() int {
	return u.Counter
}

func (u *ioManagerSpy) ComputeFolder() string {
	return u.path.ComputeFolder()
}

func (u *ioManagerSpy) String() string {
	return u.path.String()
}

func (u *ioManagerSpy) Write(p []byte) (n int, err error) {
	return u.buf.Write(p)
}

func NewIoManagerSpy(path path.Path) *ioManagerSpy {
	return &ioManagerSpy{Counter: 0, path: path}
}

const (
	BASE_DIR             = "~"
	FOLDER               = ".config/korn/builds"
	BUILD_NAME           = "testingBuild"
	INIT_FILE            = "init.lua"
	PACKAGES_FILE        = "packages.lua"
	CONFIGURATION_PLUGIN = "korsmakolnikov/kornvim_configurator"
)

var _ smartio.SmartIO = (*ioManagerSpy)(nil)

func TestNewInitTemplate(t *testing.T) {
	args := make(map[string]string)
	args[BUILD_NAME_KEY] = BUILD_NAME

	templatable, err := NewInit(args)
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}

	err = templatable.Parse()
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}
}

func TestUpsertFolder(t *testing.T) {
	path, err := path.NewPathBuilder().
		FromDir(BASE_DIR).
		WithSubFolder(filepath.Join(FOLDER, BUILD_NAME)).
		WithFile(INIT_FILE).
		Build()
	if err != nil {
		t.Fatalf("Something wrong with the PathBuilder %v", err)
	}

	templatable, err := NewInit(map[string]string{BUILD_NAME_KEY: BUILD_NAME})
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}

	u := NewIoManagerSpy(path)
	_ = templatable.Parse()
	err = templatable.Prepare(u)
	if err != nil {
		t.Fatalf("Something gone wrong preparing the template folder: %+v", err)
	}

	if u.count() != 1 {
		t.Fatalf("You asserted UpsertableIO.create was called once but it has been called %d times", u.count())
	}
}

func TestInitPointToRightBuildFolder(t *testing.T) {
	path, _ := path.NewPathBuilder().
		FromDir(BASE_DIR).
		WithSubFolder(filepath.Join(FOLDER, BUILD_NAME)).
		WithFile(INIT_FILE).
		Build()
	templatable, _ := NewInit(map[string]string{BUILD_NAME_KEY: BUILD_NAME})
	templatable.Parse()

	mockIoManager := NewIoManagerSpy(path)
	err := templatable.Execute(mockIoManager)
	if err != nil {
		t.Fatalf("Something gone wrong executing the template folder: %+v", err)
	}
	actual, _ := mockIoManager.Read()
	re1 := regexp.MustCompile(fmt.Sprintf(`lazy_root_dir = vim\.fn\.getcwd\(\) \.\. "/" \.\. "%s" \.\. "/lazy"`, BUILD_NAME))
	re2 := regexp.MustCompile(fmt.Sprintf(`lazy_root_dir = "%s/%s/%s" \.\. "/lazy"`, BASE_DIR, FOLDER, BUILD_NAME))

	for _, re := range []*regexp.Regexp{re1, re2} {
		if !re.MatchString(actual) {
			fmt.Println(actual)
			t.Fatalf("the template output doesn't not match with wanted text \n(%s)", re.String())
		}
	}
}

func TestNewPackageTemplate(t *testing.T) {
	templatable, err := NewPackage(map[string]string{BUILD_NAME_KEY: BUILD_NAME})
	if err != nil {
		t.Fatalf("Something gone wrong creating the templetable: %+v", err)
	}

	err = templatable.Parse()
	if err != nil {
		t.Fatalf("Something gone wrong parsing the template: %+v", err)
	}
}

func TestPackageUpsertFolder(t *testing.T) {
	path, _ := path.NewPathBuilder().
		FromDir(BASE_DIR).
		WithSubFolder(filepath.Join(FOLDER, BUILD_NAME)).
		WithFile(PACKAGES_FILE).
		Build()
	ioMenagerSpy := NewIoManagerSpy(path)
	templatable, _ := NewPackage(map[string]string{BUILD_NAME_KEY: BUILD_NAME, CONFIGURATION_PLUGIN_KEY: CONFIGURATION_PLUGIN})
	_ = templatable.Parse()
	err := templatable.Prepare(ioMenagerSpy)
	if err != nil {
		t.Fatalf("Something gone wrong preparing the template folder: %+v", err)
	}

	if ioMenagerSpy.count() != 1 {
		t.Fatalf("You asserted UpsertableIO.create was called once but it has been called %d times", ioMenagerSpy.count())
	}
}

func TestPackageIncludeTheConfiguratorPlugin(t *testing.T) {
	path, _ := path.NewPathBuilder().
		FromDir(BASE_DIR).
		WithSubFolder(filepath.Join(FOLDER, BUILD_NAME)).
		WithFile(PACKAGES_FILE).
		Build()
	ioMenagerSpy := NewIoManagerSpy(path)
	templatable, _ := NewPackage(map[string]string{BUILD_NAME_KEY: BUILD_NAME, CONFIGURATION_PLUGIN_KEY: CONFIGURATION_PLUGIN})

	err := templatable.Parse()
	if err != nil {
		t.Fatalf("Something gone wrong while parsing the template: %+v", err)
	}
	err = templatable.Prepare(ioMenagerSpy)
	if err != nil {
		t.Fatalf("Something gone wrong while preparing IO for the template: %+v", err)
	}
	err = templatable.Execute(ioMenagerSpy)
	if err != nil {
		t.Fatalf("Something gone wrong while executing the template folder: %+v", err)
	}
	actual, err := ioMenagerSpy.Read()
	if err != nil {
		t.Fatalf("Something gone wrong while reading the template content folder: %+v", err)
	}
	re1 := regexp.MustCompile(`"korsmakolnikov/kornvim_configurator",`)
	re2 := regexp.MustCompile(`require\('kornvim_configurator'\)\.setup\(\)`)

	for _, re := range []*regexp.Regexp{re1, re2} {
		if !re.MatchString(actual) {
			fmt.Println(actual)
			t.Fatalf("the template output doesn't not match with wanted text [%s]", re.String())
		}
	}
}
