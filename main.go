package main

import (
	"fmt"
	"os"

	"github.com/jpzk/habitmcp-tui/internal/ui"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

func main() {
	rootCmd := &cobra.Command{
		Use:     "habitmcp",
		Short:   "HabitMCP CLI - Terminal-based habit tracking",
		Version: version,
		Run: func(cmd *cobra.Command, args []string) {
			if err := ui.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
		},
	}

	rootCmd.AddCommand(versionCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("habitmcp version %s\n", version)
		},
	}
}
