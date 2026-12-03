package cloud

import (
	"github.com/spf13/cobra"
)

// Command represents the cloud command.
var Command = &cobra.Command{
	Use:   "cloud",
	Short: "Interact with New Relic cloud",
}
