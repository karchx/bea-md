package main

import (
	"fmt"
	"os"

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
	fmt.Println("execute")
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
