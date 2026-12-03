package pathpoint

import (
	"github.com/spf13/cobra"
)

// Command represents the pathpoint command.
var Command = &cobra.Command{
	Use:   "pathpoint",
	Short: "Interact with New Relic pathpoint",
}
