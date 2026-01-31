package configuration

type wrapper struct{}

func (w *wrapper) ConfigFileUsed() string {
	return ""
}

func (w *wrapper) Set() {

}

func (w *wrapper) WriteConfigAs() error {
	return nil

}

func (w *wrapper) GetString() string {
	return ""

}

func (w *wrapper) ReadInConfig() error {
	return nil
}

func (w *wrapper) Unmarshal() error {
	return nil
}
