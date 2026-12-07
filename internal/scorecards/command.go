package scorecards

import (
	"github.com/spf13/cobra"
)

// Command represents the scorecards command.
var Command = &cobra.Command{
	Use:   "scorecards",
	Short: "Interact with New Relic scorecards",
}
