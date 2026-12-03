package alerts

import (
	"github.com/spf13/cobra"
)

// Command represents the alerts command.
var Command = &cobra.Command{
	Use:   "alerts",
	Short: "Interact with New Relic alerts",
}
