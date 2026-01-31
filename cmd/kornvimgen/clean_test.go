package main

import (
	"testing"
)

func TestCleanCmd(t *testing.T) {
	rhm := &handleResultMock{}
	configMock := NewConfigMock(t)
	executeClean(cleanCmd, []string{"my_build"}, &configMock, rhm)
	if rhm.counterFailure != 0 {
		t.Fatalf("errors executing the clean cmd: %+v", rhm.errors)
	}
}
