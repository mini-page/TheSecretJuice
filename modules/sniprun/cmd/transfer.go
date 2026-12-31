package cmd

import (
	"fmt"
	"os"

	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/store"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
}

var exportCmd = &cobra.Command{
	Use:   "export <file.json>",
	Short: "Export saved snips DB to a JSON file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		st, err := store.Open(GetConfigDir())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
			os.Exit(1)
		}
		if err := st.Export(args[0]); err != nil {
			fmt.Fprintf(os.Stderr, "Export failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Exported %d snip(s) to %s\n", len(st.Entries), args[0])
	},
}

var importCmd = &cobra.Command{
	Use:   "import <file.json>",
	Short: "Import snips from a JSON export file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		st, err := store.Open(GetConfigDir())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
			os.Exit(1)
		}
		n, err := st.Import(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Import failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Imported %d snip(s) from %s\n", n, args[0])
	},
}
