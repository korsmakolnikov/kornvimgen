package internal

type ResultManager interface {
	HandleError(msg string, err error)
	HandleSuccess(msg string)
}
