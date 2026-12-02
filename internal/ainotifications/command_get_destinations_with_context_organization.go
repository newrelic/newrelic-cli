package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getDestinationsOrganizationCursor string
)

var CmdGetDestinationsOrganization = &cobra.Command{
	Use:   "get-destinations-organization",
	Short: "Get New Relic notifications destinations for the organization",
	Long:  "Get New Relic notifications destinations scoped to the organization.",
	Example: `newrelic ainotifications get-destinations-organization
newrelic ainotifications get-destinations-organization --cursor abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		var cursor *string
		if cmd.Flags().Changed("cursor") {
			cursor = &getDestinationsOrganizationCursor
		}
		result, err := client.NRClient.Notifications.GetDestinationsOrganization(cursor, nil, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetDestinationsOrganization)
	CmdGetDestinationsOrganization.Flags().StringVar(&getDestinationsOrganizationCursor, "cursor", "", "The cursor for pagination")
}
