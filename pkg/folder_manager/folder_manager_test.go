package folder_manager

/*
 * Package requirements:
 * Store the base builds and configuration path
 * the name of the config file is always korn
 * the builds folder is always in the base folder
 * the package has to compute:
 * - config file path (base + config file name)
 * - builds folder path (base + builds folder name)
 * - the path of a individual build (base + builds folder name + build name) ! This is called during the New command
 * - the path of the init.lua file (base + builds folder name + build name + lua folder + init.lua)
 * - the path of the package file  (base + builds folder name + build name + lua folder + packages.lua)
 */

import (
	"fmt"
	"testing"
)

const (
	wantedBasePath = "/home/user/.config/korn"
	buildName      = "testingBuild"
	customBasePath = "/home/user/korn"
)

func TestItStoresAndReturnTheBasePath(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)

	if storedPath := fm.BasePath(); storedPath != wantedBasePath {
		t.Fail()
	}
}

func TestItReturnsTheBuildsFolder(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)

	if buildsPath := fm.BuildsPath(); buildsPath != fmt.Sprintf("%s/builds", wantedBasePath) {
		t.Fatalf("the builds folder %s is wrong", buildsPath)
	}
}

func TestItReturnsIndividualBuildPath(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)

	if _, err := fm.BuildPath(); err == nil {
		t.Fatalf("FolderManager.BuildPath does not return the error %v", err)
		t.FailNow()
	}

	fm.WithBuild(buildName)
	if buildPath, err := fm.BuildPath(); err != nil || buildPath != fmt.Sprintf("%s/builds/%s", wantedBasePath, buildName) {
		if err != nil {
			t.Fatalf("FolderManager.BuildPath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the build folder %s is not what I'm expecting", buildPath)
	}
}

func TestItReturnsLuaInitFileOfABuild(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)
	fm.WithBuild(buildName)
	expected := fmt.Sprintf("%s/builds/%s/lua/init.lua", wantedBasePath, buildName)

	if initFile, err := fm.InitFilePath(); initFile != expected {
		if err != nil {
			t.Fatalf("FolderManager.InitFilePath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the init file path %s is not what I'm expecting: %s", initFile, expected)
	}
}

func TestItReturnsLuaPackageFileOfABuild(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)
	fm.WithBuild(buildName)
	expected := fmt.Sprintf("%s/builds/%s/lua/packages.lua", wantedBasePath, buildName)

	if initFile, err := fm.PackageFilePath(); initFile != expected {
		if err != nil {
			t.Fatalf("FolderManager.InitFilePath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the init file path %s is not what I'm expecting: %s", initFile, expected)
	}
}

func TestItHandlesCustomBaseFolder(t *testing.T) {
	fm := NewFolderManager(customBasePath)
	fm.WithBuild(buildName)

	if storedPath := fm.BasePath(); storedPath != customBasePath {
		t.Fail()
	}
	if buildsPath := fm.BuildsPath(); buildsPath != fmt.Sprintf("%s/builds", customBasePath) {
		t.Fatalf("the builds folder %s is wrong", buildsPath)
	}
	if buildPath, err := fm.BuildPath(); err != nil || buildPath != fmt.Sprintf("%s/builds/%s", customBasePath, buildName) {
		if err != nil {
			t.Fatalf("FolderManager.BuildPath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the build folder %s is not what I'm expecting", buildPath)
	}
	expected := fmt.Sprintf("%s/builds/%s/lua/init.lua", customBasePath, buildName)
	if initFile, err := fm.InitFilePath(); initFile != expected {
		if err != nil {
			t.Fatalf("FolderManager.InitFilePath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the init file path %s is not what I'm expecting: %s", initFile, expected)
	}
	expected = fmt.Sprintf("%s/builds/%s/lua/packages.lua", customBasePath, buildName)

	if initFile, err := fm.PackageFilePath(); initFile != expected {
		if err != nil {
			t.Fatalf("FolderManager.InitFilePath returns the error %v", err)
			t.FailNow()
		}
		t.Fatalf("the init file path %s is not what I'm expecting: %s", initFile, expected)
	}
}
