package main

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/karchx/bea-md/ui"
	"github.com/spf13/cobra"
)

var (
	Version = "0.0.0"

	rootCmd = &cobra.Command{
		Use:   "beamd [SOURCE[DIR]]",
		Short: "Render markdwon on the CLI",
		Long:  "",
		RunE:  execute,
	}
)

func execute(cmd *cobra.Command, args []string) error {
	if err := runTUI("./test.md", ""); err != nil {
		return err
	}
	return nil
}

func runTUI(path string, content string) error {
	cfg, err := env.ParseAs[ui.Config]()
	if err != nil {
		return fmt.Errorf("error parsing config: %v", err)
	}

	cfg.Path = path
	// cfg.GlamourMaxWidth = width
	// cfg.EnableMouse = mouse

	if _, err := ui.NewProgram(cfg, content).Run(); err != nil {
		return fmt.Errorf("unable to run tui program: %w", err)
	}
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
