package path

import (
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"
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
	rapid.Check(t, func(t *rapid.T) {
		genAbsPath := func() string {
			parts := rapid.SliceOfN(rapid.StringMatching(`[a-zA-Z0-9_-]+`), 3, 3).Draw(t, "parts")
			return "/" + filepath.Join(parts...)
		}
		genIdentifier := func() string { return rapid.StringMatching(`[a-zA-Z0-9_-]+`).Draw(t, "file") }

		base := genAbsPath()
		folder := genIdentifier()
		file := genIdentifier()

		p := &SmartPath{
			base:   base,
			folder: folder,
			file:   file,
		}

		marshaled, err := p.MarshalYAML()
		if err != nil {
			t.Fatalf("marshal error %v", err)
		}

		yml, err := yaml.Marshal(marshaled)
		if err != nil {
			t.Fatalf("yaml marshal error %v", err)
		}

		node := &yaml.Node{}
		if err := yaml.Unmarshal(yml, node); err != nil {
			t.Fatalf("yaml binary unmarshal error %v", err)
		}

		res := &SmartPath{}
		if err := res.UnmarshalYAML(node); err != nil {
			t.Fatalf("unmarshal error %v", err)
		}
		if !equatePath(p, res) {
			t.Fatalf("roundtrip mismatch\noriginal: %+v\nunmarshaled: %+v", p, res)
		}

	})
}

func equatePath(original, new *SmartPath) bool {
	return original.base == new.base &&
		original.folder == new.folder &&
		original.file == new.file
}
