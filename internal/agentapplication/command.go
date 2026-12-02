package agentapplication

import (
	"github.com/spf13/cobra"
)

// Command represents the agentapplication command.
var Command = &cobra.Command{
	Use:   "agentapplication",
	Short: "Interact with New Relic agentapplication",
}
