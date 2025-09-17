package folder_manager

import "fmt"

type TestSubject struct {
	fm       *FolderManager
	errorReg []error
}

func Setup(basePath string) *TestSubject {
	return &TestSubject{
		fm: NewFolderManager(basePath),
	}
}

func (t *TestSubject) SetBuildName(buildName string) *TestSubject {
	t.fm.WithBuild(buildName)
	return t
}

func (t *TestSubject) AssertBasePathIs(expected string) *TestSubject {
	if storedPath := t.fm.BasePath(); storedPath != expected {
		err := fmt.Errorf("the expected basePath %s doesn't match the output of FolderManager.BasePath: %s", expected, storedPath)
		t.errorReg = append(t.errorReg, err)
	}
	return t
}

func (t *TestSubject) AssertBuildsPathIS(expected string) *TestSubject {
	if buildsPath := t.fm.BuildsPath(); buildsPath != expected {
		t.errorReg = append(t.errorReg, fmt.Errorf("the expected builds path %s doesn't match the output of FolderManager.BuildsPath: %s", expected, buildsPath))
	}
	return t
}

func (t *TestSubject) AssertIndividualBuildPathIs(expected string) *TestSubject {
	buildPath, err := t.fm.BuildPath()
	if err != nil {
		t.errorReg = append(t.errorReg, fmt.Errorf("FolderManager.BuildPath returns the error %v", err))
	}
	if buildPath != expected {
		t.errorReg = append(t.errorReg, fmt.Errorf("the build folder %s doesn't match the output of FolderManager.BuildPath %s", expected, buildPath))
	}
	return t
}

func (t *TestSubject) AssertInitFilePathIs(expected string) *TestSubject {
	initFile, err := t.fm.InitFilePath()
	if err != nil {
		t.errorReg = append(t.errorReg, fmt.Errorf("FolderManager.InitFilePath returns the error %v", err))
	}
	if initFile != expected {
		t.errorReg = append(t.errorReg, fmt.Errorf("the init file path %s is not what I'm expecting: %s", initFile, expected))
	}
	return t
}

func (t *TestSubject) AssertPackageFilePathIs(expected string) *TestSubject {
	initFile, err := t.fm.PackageFilePath()
	if err != nil {
		t.errorReg = append(t.errorReg, fmt.Errorf("FolderManager.InitFilePath returns the error %v", err))
	}
	if initFile != expected {
		t.errorReg = append(t.errorReg, fmt.Errorf("the package file path %s is not what I'm expecting: %s", initFile, expected))
	}
	return t
}

func (t *TestSubject) AssertLazyFolderPathIs(expected string) *TestSubject {
	lazyFolder, err := t.fm.LazyFolderPath()
	if err != nil {
		t.errorReg = append(t.errorReg, fmt.Errorf("FolderManager.LazyFolderPath returns the error %v", err))
	}
	if lazyFolder != expected {
		t.errorReg = append(t.errorReg, fmt.Errorf("the lazy folder path %s is not what I'm expecting: %s", initFile, expected))
	}
	return t
}

func (t *TestSubject) Error() error {
	for _, err := range t.errorReg {
		if err != nil {
			return err
		}
	}

	return nil
}
