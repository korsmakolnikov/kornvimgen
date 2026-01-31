package internal

import (
	"fmt"
	"os"
)

type CaseHandler struct{}

func (_ *CaseHandler) HandleError(msg string, err error) {
	fmt.Println("[error]", msg, err)
	os.Exit(1)
}

func (_ *CaseHandler) HandleSuccess(msg string) {
	fmt.Println("[info]", msg)
}
