package logconfigurations

import (
	"github.com/spf13/cobra"
)

// Command represents the logconfigurations command.
var Command = &cobra.Command{
	Use:   "logconfigurations",
	Short: "Interact with New Relic logconfigurations",
}
