package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/store"
	"github.com/spf13/cobra"
)

var (
	saveDesc     string
	saveCategory string
)

func init() {
	saveCmd.Flags().StringVarP(&saveDesc, "desc", "d", "", "Optional description")
	saveCmd.Flags().StringVarP(&saveCategory, "category", "c", "custom", "Optional category")
	rootCmd.AddCommand(saveCmd)
}

var saveCmd = &cobra.Command{
	Use:   "save <alias> <command...>",
	Short: "Save a command under a short alias in the snip DB",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		alias := args[0]
		command := strings.Join(args[1:], " ")

		st, err := store.Open(GetConfigDir())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
			os.Exit(1)
		}
		if err := st.Save(alias, command, saveDesc, saveCategory); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving snip: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved '%s' -> %s\n", alias, command)
	},
}
