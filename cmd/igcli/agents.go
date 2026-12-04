package main

import (
	_ "embed"
	"strings"

	"github.com/spf13/cobra"
)

// agentsGuide is how an AI agent should drive igcli's commands on a person's
// behalf. It ships in the binary so that it always matches the igcli
// installed, and any agent allowed to run igcli can read it (#323).
//
//go:embed agents.md
var agentsGuide string

// newAgentsHelp is `igcli help agents`: a help topic rather than a command,
// since it is reference and does nothing.
func newAgentsHelp() *cobra.Command {
	return &cobra.Command{
		Use:   "agents",
		Short: "How an AI agent should use igcli's commands",
		Long:  strings.TrimSpace(agentsGuide),
	}
}
