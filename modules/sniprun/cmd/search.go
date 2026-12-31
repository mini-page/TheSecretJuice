package cmd

import "github.com/spf13/cobra"

func init() {
	rootCmd.AddCommand(searchCmd)
}

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Interactive Bubble Tea search & run saved snips",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		q := ""
		if len(args) == 1 {
			q = args[0]
		}
		runInteractiveSearch(q)
	},
}
