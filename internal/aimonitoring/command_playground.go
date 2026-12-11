package aimonitoring

import (
	"github.com/spf13/cobra"
)

var cmdPlayground = &cobra.Command{
	Use:     "playground",
	Short:   "Interact with the New Relic AI Monitoring playground",
	Long:    "Interact with the New Relic AI Monitoring playground",
	Example: "newrelic aimonitoring playground --help",
}

func init() {
	Command.AddCommand(cmdPlayground)
}
