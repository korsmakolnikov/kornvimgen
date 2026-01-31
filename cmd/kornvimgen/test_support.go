package main

import (
	"testing"

	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/korsmakolnikov/kornvimgen/internal/path"
)

type configMock struct {
	addBuild int
	store    int
	t        *testing.T
}

func NewConfigMock(t *testing.T) configMock {
	return configMock{
		t: t,
	}
}

func (c *configMock) AddBuild(_ configuration.Build) error {
	c.addBuild++
	return nil
}
func (c *configMock) Store() error {
	c.store++
	return nil
}

func (c *configMock) GetBuildPath(build string) (path.Path, error) {
	if "" == build {
		c.t.Fatal("an attempt to use the configuration with an empty build has been made")
	}

	path, err := path.NewPathBuilder().FromDir("/home/user/").WithSubFolder(build).Build()
	if err != nil {
		return nil, err
	}

	return path, nil
}

func (c *configMock) spy() (int, int) { return c.addBuild, c.store }

type handleResultMock struct {
	counterSuccess int
	counterFailure int
	msgs           []string
	errors         []error
}

func (h *handleResultMock) HandleSuccess(msg string) {
	h.msgs = append(h.msgs, msg)
	h.counterSuccess++
}

func (h *handleResultMock) HandleError(msg string, err error) {
	h.msgs = append(h.msgs, msg)
	h.errors = append(h.errors, err)
	h.counterFailure++
}
