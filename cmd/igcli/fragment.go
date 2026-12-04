package main

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
)

// fragmentURL is the IlyshaGram fragment/LunaX marketplace.
const fragmentURL = "http://26.97.4.152:8080"

// newFragmentCmd is `igcli fragment`: the username, number and gift
// marketplace that belongs to this deployment, opened in the default browser.
func newFragmentCmd() *cobra.Command {
	url := fragmentURL
	cmd := &cobra.Command{
		Use:   "fragment",
		Short: "Open the IlyshaGram fragment (LunaX) in a browser",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := openExternal(url); err != nil {
				return fmt.Errorf("open %s: %w", url, err)
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), url)
			return nil
		},
	}
	cmd.Flags().StringVar(&url, "url", fragmentURL, "the fragment address to open")
	return cmd
}

// openExternal hands a URL to the platform's default handler. Direct exec
// rather than a shell, so no part of the address is parsed as a command.
func openExternal(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
