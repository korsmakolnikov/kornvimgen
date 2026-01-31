package main

import (
	"testing"
)

func TestNewCmd(t *testing.T) {
	resultHandlerMock := &handleResultMock{}
	configMock := &configMock{}
	executeNew(newCmd, []string{"testBuild"}, configMock, resultHandlerMock)

	if resultHandlerMock.counterFailure > 0 {
		t.Fatalf("new command fail with error %+v", resultHandlerMock.errors)
	}

	if addBuildCalls, storeCalls := configMock.spy(); addBuildCalls < 1 || storeCalls < 1 {
		t.Fatalf("configuration hasn't been handled during the new commands")
	}
}
