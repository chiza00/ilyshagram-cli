package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/ilyashagram/igcli/internal/plugins"
)

// newPluginsCmd is `igcli plugins`: what is installed and which Python
// interpreter will run it. It never needs an account, so a person can debug a
// plugin before opening the client.
func newPluginsCmd() *cobra.Command {
	dir := plugins.DefaultDir()
	cmd := &cobra.Command{
		Use:   "plugins",
		Short: "List installed Python plugins and their commands",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			log, _ := zap.NewDevelopment()
			manager := plugins.LoadDir(dir, log)
			defer manager.Close()
			out := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(out, "plugin directory: %s\n", dir)
			if manager.Count() == 0 {
				_, _ = fmt.Fprintln(out, "no plugins loaded")
				return nil
			}
			for _, c := range manager.Commands() {
				_, _ = fmt.Fprintf(out, "%-20s %-18s %s\n", c.Plugin, c.Name, c.Title)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", dir, "plugin directory to inspect")
	return cmd
}
