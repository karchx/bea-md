package ui

type Config struct {
	HomeDir         string `env:"HOME"`
	Path            string
	GlamourMaxWidth uint
	GlamourStyle    string `env:"GLAMOUR_STYLE"`
	EnableMouse     bool
}
