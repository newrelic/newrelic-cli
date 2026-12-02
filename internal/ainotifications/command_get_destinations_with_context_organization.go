package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var CmdGetDestinationsOrganization = &cobra.Command{
	Use:     "get-destinations-organization",
	Short:   "Get AI notifications destinations for the organization",
	Long:    "Get AI notifications destinations scoped to the organization.",
	Example: `newrelic ainotifications get-destinations-organization`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Notifications.GetDestinationsOrganization(nil, nil, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetDestinationsOrganization)
}
