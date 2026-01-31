package configuration

import (
	"testing"

	"github.com/korsmakolnikov/kornvimgen/internal/path"
)

func TestConfiguration_keep_track_of_builds(t *testing.T) {
	config := Default()

	build := Build{Name: "testBuild"}
	config.AddBuild(build)
	var found string
	for _, b := range config.getBuildsList() {
		if build.Name == b {
			found = b
		}
	}

	if "" == found {
		t.Fatalf("the configuration doesn't contain the build added, %#v", config)
	}
}

func TestConfigurration_dedups_builds(t *testing.T) {
	config := Default()

	build := Build{Name: "testBuild"}
	err := config.AddBuild(build)
	if err != nil {
		t.Fatalf("the configuration fails unexpectedly adding a build to the database: %v", err)
	}

	err = config.AddBuild(build)
	if err == nil {
		t.Fatal("the configuration doesn't not prevent user to add multiple configuration with the same name")
	}
}

func TestConfiguration_returns_path_of_a_build(t *testing.T) {
	config := Default()

	build := Build{Name: "testBuild"}
	err := config.AddBuild(build)
	if err != nil {
		t.Fatalf("the configuration fails unexpectedly adding a build to the database: %v", err)
	}

	_, err = config.GetBuildPath(build.Name)
	if err == nil {
		t.Fatal("the configuration is returning invalid or nil build's path")
	}

	p, err := path.NewFromDirPath("/home/user/.config")
	if err != nil {
		t.Fatal("casting the path fails")
	}

	err = config.AddBuild(Build{Name: "newTestBuild", Path: p})
	if err != nil {
		t.Fatalf("adding a second build fails unexpectedly, %v", err)
	}

	newBuildPath, err := config.GetBuildPath("newTestBuild")
	if err != nil {
		t.Fatalf("the configuration is failing returning build's path: %v", err)
	}

	if p.String() != newBuildPath.String() {
		t.Fatalf("the configuration doesn't return the expected build's path %s != %s", p, newBuildPath)
	}
}

func TestConfigutraion_deleting_a_build(t *testing.T) {
	config := Default()
	p, err := path.NewFromDirPath("/home/user/.config")
	if err != nil {
		t.Fatal("casting the path fails")
	}

	err = config.AddBuild(Build{Name: "newTestBuild", Path: p})
	if err != nil {
		t.Fatalf("adding a second build fails unexpectedly, %v", err)
	}

	_, err = config.GetBuildPath("newTestBuild")
	if err != nil {
		t.Fatalf("the configuration is failing returning build's path: %v", err)
	}

	err = config.DeleteBuild("newTestBuild")
	if err != nil {
		t.Fatalf("the configuration fails deleting a build from the database: %v", err)
	}

	_, err = config.GetBuildPath("newTestBuild")
	if err == nil {
		t.Fatal("the configuration has not deleted properly the build")
	}
}

func TestConfiguratio_keeps_the_current_build(t *testing.T) {
	config := Default()
	p, err := path.NewFromDirPath("/home/user/.config")
	if err != nil {
		t.Fatal("casting the path fails")
	}

	err = config.AddBuild(Build{Name: "newTestBuild", Path: p})
	if err != nil {
		t.Fatalf("adding a second build fails unexpectedly, %v", err)
	}

	_, err = config.GetCurrentPath()
	if err == nil {
		t.Fatal("configuration is returning a non existing current build")
	}

	config.CurrentBuild = "newTestBuild"

	currentBuildPath, err := config.GetCurrentPath()
	if err != nil {
		t.Fatalf("configuration is not returning the current build: %v", err)
	}

	if currentBuildPath.String() != p.String() {
		t.Fatalf("the returned current configuration is not the correct one: %s != %s", currentBuildPath, p)
	}
}
