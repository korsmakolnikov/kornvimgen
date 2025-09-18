package folder_manager

import (
	"errors"
	"path/filepath"
)

const (
	buildsFolder = "builds"
	initFile     = "lua/init.lua"
	packageFile  = "lua/packages.lua"
	lazyFolder   = "lazy"
)

type FolderManager struct {
	basePath  string
	buildName string
}

func NewFolderManager(basePath string) *FolderManager {
	return &FolderManager{
		basePath: basePath,
	}
}

func (fm *FolderManager) BuildName() string {
	return fm.buildName
}

func (fm *FolderManager) WithBuild(buildName string) *FolderManager {
	fm.buildName = buildName
	return fm
}

func (fm *FolderManager) validate() error {
	if fm.buildName == "" {
		return errors.New("build name is undefined")
	}
	return nil
}

func (fm *FolderManager) BasePath() string {
	return fm.basePath
}

func (fm *FolderManager) BuildsPath() string {
	return filepath.Join(fm.basePath, buildsFolder)
}

func (fm *FolderManager) BuildPath() (string, error) {
	err := fm.validate()
	if err != nil {
		return "", err
	}

	return filepath.Join(fm.basePath, buildsFolder, fm.buildName), nil
}

func (fm *FolderManager) InitFilePath() (string, error) {
	err := fm.validate()
	if err != nil {
		return "", err
	}

	return filepath.Join(fm.basePath, buildsFolder, fm.buildName, initFile), nil
}

func (fm *FolderManager) PackageFilePath() (string, error) {
	err := fm.validate()
	if err != nil {
		return "", err
	}

	return filepath.Join(fm.basePath, buildsFolder, fm.buildName, packageFile), nil
}

func (fm *FolderManager) LazyFolderPath() (string, error) {
	err := fm.validate()
	if err != nil {
		return "", err
	}

	return filepath.Join(fm.basePath, buildsFolder, fm.buildName, lazyFolder), nil
}
