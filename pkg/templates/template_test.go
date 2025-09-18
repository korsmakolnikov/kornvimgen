package templates

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"

	"github.com/korsmakolnikov/kornvimgen/pkg/folder_manager"
	"github.com/korsmakolnikov/kornvimgen/pkg/io_manager"
)

type UpsertableMock struct {
	Counter int
	buf     bytes.Buffer
}

func (u *UpsertableMock) Touch() error {
	u.Counter++
	return nil
}

func (u *UpsertableMock) String() (string, error) {
	return u.buf.String(), nil
}

func (u *UpsertableMock) count() int {
	return u.Counter
}

func (u *UpsertableMock) Path() string {
	return ""
}

func (u *UpsertableMock) Write(p []byte) (n int, err error) {
	return u.buf.Write(p)
}

func MockUpsertableIO() *UpsertableMock {
	return &UpsertableMock{Counter: 0}
}

const (
	BASE_PATH  = "/home/user/.config/kornvim"
	BUILD_NAME = "testingBuild"
)

var _ io_manager.SmartIO = (*UpsertableMock)(nil)
var _ Templetable = (*InitTemplate)(nil)

func TestNewInitTemplate(t *testing.T) {
	fm := folder_manager.NewFolderManager(BASE_PATH).WithBuild(BUILD_NAME)
	templatable, err := NewInit(fm)
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}

	err = templatable.Parse()
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}
}

func TestUpsertFolder(t *testing.T) {
	fm := folder_manager.
		NewFolderManager(BASE_PATH).
		WithBuild(BUILD_NAME)
	templatable, err := NewInit(fm)
	if err != nil {
		t.Fatalf("Something gone wrong creating the template: %+v", err)
	}
	u := MockUpsertableIO()
	templatable.WithIoManager(u)
	_ = templatable.Parse()
	_, err = templatable.Prepare()
	if err != nil {
		t.Fatalf("Something gone wrong preparing the template folder: %+v", err)
	}

	if u.count() != 1 {
		t.Fatalf("You asserted UpsertableIO.create was called once but it has been called %d times", u.count())
	}
}

func TestInitPointToRightBuildFolder(t *testing.T) {
	fm := folder_manager.
		NewFolderManager(BASE_PATH).
		WithBuild(BUILD_NAME)
	templatable, _ := NewInit(fm)
	err := templatable.Parse()

	var buf bytes.Buffer
	err = templatable.Execute(&buf)
	if err != nil {
		t.Fatalf("Something gone wrong executing the template folder: %+v", err)
	}
	actual := buf.String()
	re1 := regexp.MustCompile(fmt.Sprintf(`lazy_root_dir = vim\.fn\.getcwd\(\) \.\. "/" \.\. "%s" \.\. "/lazy"`, BUILD_NAME))
	re2 := regexp.MustCompile(fmt.Sprintf(`lazy_root_dir = "%s/builds/%s" \.\. "/lazy"`, BASE_PATH, BUILD_NAME))

	for _, re := range []*regexp.Regexp{re1, re2} {
		if !re.MatchString(actual) {
			fmt.Println(actual)
			t.Fatalf("the template output doesn't not match with wanted text [%s]", re.String())
		}
	}
}

func TestNewPackageTemplate(t *testing.T) {
	fm := folder_manager.
		NewFolderManager(BASE_PATH).
		WithBuild(BUILD_NAME)
	templatable, err := NewPackage(fm)
	templatable.WithDefaultPlugin("korsmakolnikov/kornvim_configurator")
	if err != nil {
		t.Fatalf("Something gone wrong creating the templetable: %+v", err)
	}

	err = templatable.Parse()
	if err != nil {
		t.Fatalf("Something gone wrong parsing the template: %+v", err)
	}
}

func TestPackageUpsertFolder(t *testing.T) {
	u := &UpsertableMock{}
	fm := folder_manager.
		NewFolderManager(BASE_PATH).
		WithBuild(BUILD_NAME)
	templatable, err := NewPackage(fm)
	templatable.WithDefaultPlugin("korsmakolnikov/kornvim_configurator")
	_ = templatable.Parse()
	templatable.WithIoManager(u)
	_, err = templatable.Prepare()
	if err != nil {
		t.Fatalf("Something gone wrong preparing the template folder: %+v", err)
	}

	if u.count() != 1 {
		t.Fatalf("You asserted UpsertableIO.create was called once but it has been called %d times", u.count())
	}
}

func TestPackageIncludeTheConfiguratorPlugin(t *testing.T) {
	u := &UpsertableMock{}
	configurationPlugin := "korsmakolnikov/kornvim_configurator"
	fm := folder_manager.
		NewFolderManager(BASE_PATH).
		WithBuild(BUILD_NAME)
	templatable, err := NewPackage(fm)
	err = templatable.
		WithDefaultPlugin(configurationPlugin).
		Parse()
	templatable.WithIoManager(u)
	if err != nil {
		t.Fatalf("Something gone wrong while parsing the template: %+v", err)
	}
	ioManager, err := templatable.Prepare()
	if err != nil {
		t.Fatalf("Something gone wrong while preparing IO for the template: %+v", err)
	}
	err = templatable.Execute(ioManager)
	if err != nil {
		t.Fatalf("Something gone wrong while executing the template folder: %+v", err)
	}
	actual, err := ioManager.String()
	if err != nil {
		t.Fatalf("Something gone wrong while reading the template content folder: %+v", err)
	}
	re1 := regexp.MustCompile(`"korsmakolnikov/kornvim_configurator",`)
	re2 := regexp.MustCompile(`require\('kornvim_configurator'\)\.setup\(\)`)

	for _, re := range []*regexp.Regexp{re1, re2} {
		if !re.MatchString(actual) {
			t.Fatalf("the template output doesn't not match with wanted text [%s]", re.String())
		}
	}
}
