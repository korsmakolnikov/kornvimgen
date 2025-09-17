package folder_manager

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
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	if err := fmTest.AssertBasePathIs(wantedBasePath).Error(); err != nil {
		t.Fatal(err)
	}
}

func TestItReturnsTheBuildsFolder(t *testing.T) {
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	expected := fmt.Sprintf("%s/builds", wantedBasePath)

	if err := fmTest.AssertBuildsPathIS(expected).Error(); err != nil {
		t.Fatal(err)
	}
}

func TestItFailsIftheBuildNameHasntBeenSet(t *testing.T) {
	fm := NewFolderManager(wantedBasePath)

	if _, err := fm.BuildPath(); err == nil {
		t.Fatalf("FolderManager.BuildPath does not return the error %v", err)
	}
	if _, err := fm.InitFilePath(); err == nil {
		t.Fatalf("FolderManager.BuildPath does not return the error %v", err)
	}
	if _, err := fm.PackageFilePath(); err == nil {
		t.Fatalf("FolderManager.BuildPath does not return the error %v", err)
	}
}

func TestItReturnsIndividualBuildPath(t *testing.T) {
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	expected := fmt.Sprintf("%s/builds/%s", wantedBasePath, buildName)
	if err := fmTest.AssertIndividualBuildPathIs(expected).Error(); err != nil {
		t.Fatal(err)
	}
}

func TestItReturnsLuaInitFileOfABuild(t *testing.T) {
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	expected := fmt.Sprintf("%s/builds/%s/lua/init.lua", wantedBasePath, buildName)
	if err := fmTest.AssertInitFilePathIs(expected).Error(); err != nil {
		t.Fatal(err)
	}
}

func TestItReturnsLuaPackageFileOfABuild(t *testing.T) {
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	expected := fmt.Sprintf("%s/builds/%s/lua/packages.lua", wantedBasePath, buildName)
	if err := fmTest.AssertPackageFilePathIs(expected).Error(); err != nil {
		t.Fatal(err)
	}
}

func TestItReturnsTheLazyFolder(t *testing.T) {
	fmTest := Setup(wantedBasePath).SetBuildName(buildName)
	expected := fmt.Sprintf("%s/builds/%s/lazy", wantedBasePath, buildName)
	if err := fmTest.AssertLazyFolderPathIs(expected).Error(); err != nil {
		t.Fatal(err)
	}

}
func TestItHandlesCustomBaseFolder(t *testing.T) {
	fmTest := Setup(customBasePath).SetBuildName(buildName)

	fmTest.AssertBasePathIs(customBasePath).
		AssertBuildsPathIS(fmt.Sprintf("%s/builds", customBasePath)).
		AssertIndividualBuildPathIs(fmt.Sprintf("%s/builds/%s", customBasePath, buildName)).
		AssertInitFilePathIs(fmt.Sprintf("%s/builds/%s/lua/init.lua", customBasePath, buildName)).
		AssertPackageFilePathIs(fmt.Sprintf("%s/builds/%s/lua/packages.lua", customBasePath, buildName)).
		AssertLazyFolderPathIs(fmt.Sprintf("%s/builds/%s/lazy", customBasePath, buildName))

	if err := fmTest.Error(); err != nil {
		t.Fatal(err)
	}
}
