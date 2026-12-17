package organization

import (
	"github.com/spf13/cobra"
)

// Command represents the organization command.
var Command = &cobra.Command{
	Use:   "organization",
	Short: "Interact with New Relic organization",
}
