package path

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gopkg.in/yaml.v3"
)

func TestPath_new_from_path_fail_if_relative(t *testing.T) {
	_, err := NewFromFilePath("~/.config")
	if err == nil {
		t.Fatalf("NewFromPath failed to guess if path is absolute")
	}
}

func TestPath_new_from_file_path_handle_a_configuration_file(t *testing.T) {
	path, err := NewFromFilePath("/home/my_user/.config/korn/config")
	if err != nil {
		t.Fatalf("NewFromPath failed: %v", err)
	}

	if path.Base() != "/home/my_user/.config" {
		t.Fatalf("base directory /home/my_user/.config/ doesn't match %s", path.Base())
	}

	if path.Folder() != "korn" {
		t.Fatalf("subdirectory `korn` folder doesn't match %s", path.Folder())
	}

	if path.File() != "config" {
		t.Fatalf("file name `config` doesn't match %s", path.File())
	}
}

func TestPath_new_from_dir_path_handle_a_folder_path(t *testing.T) {
	wantedBase := "/home/my_user/.config/korn/builds"
	wantedSubFolder := "my_build"
	wantedFile := ""
	path, err := NewFromDirPath("/home/my_user/.config/korn/builds/my_build")

	if err != nil {
		t.Fatalf("NewFromPath failed: %v", err)
	}

	if path.Base() != wantedBase {
		t.Fatalf("base directory %s doesn't match %s", wantedBase, path.Base())
	}

	if path.Folder() != wantedSubFolder {
		t.Fatalf("subdirectory %s folder doesn't match %s", wantedSubFolder, path.Folder())
	}

	if path.File() != wantedFile {
		t.Fatalf("file name %s doesn't match %s", wantedFile, path.File())
	}
}

func TestConfiguration_can_be_serialized_and_unserialized(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	props := gopter.NewProperties(parameters)

	filepathElemGen := gen.Identifier()
	filePathGen := gen.SliceOfN(3, filepathElemGen).Map(func(parts []string) string {
		return filepath.Join("/", filepath.Join(parts...))
	})

	pathGen := gopter.CombineGens(
		filePathGen, gen.Identifier(), gen.Identifier(),
	).Map(func(vals []any) *SmartPath {
		return &SmartPath{
			base:   vals[0].(string),
			folder: vals[1].(string),
			file:   vals[2].(string),
		}
	})

	props.Property("configuration serialization/deserialization", prop.ForAll(
		func(p *SmartPath) bool {
			marshaled, err := p.MarshalYAML()
			if err != nil {
				t.Logf("marshal error: %+v", err)
				return false
			}
			yml, err := yaml.Marshal(marshaled)
			if err != nil {
				t.Logf("yaml marshal error: %+v", err)
				return false
			}

			node := &yaml.Node{}
			if err = yaml.Unmarshal(yml, node); err != nil {
				t.Logf("yaml binary unmarshal error: %+v", err)
				return false
			}

			out := &SmartPath{}
			if err = out.UnmarshalYAML(node); err != nil {
				t.Logf("unmarshal error: %+v", err)
				return false
			}

			return reflect.DeepEqual(*out, *p)
		},
		pathGen,
	))

	props.TestingRun(t)
}
