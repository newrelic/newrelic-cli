package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/notifications"
)

var (
	updateDestinationAccountID     int
	updateDestinationDestinationId string
	updateDestinationName          string
	updateDestinationScopeID       string
	updateDestinationScopeType     string
)

var CmdUpdateDestination = &cobra.Command{
	Use:     "update-destination",
	Short:   "Update an existing AI notifications destination",
	Long:    "Update an existing AI notifications destination by destination ID for the specified account.",
	Example: `newrelic ainotifications update-destination --accountId 12345 --destinationId dest456 --name my-destination --scopeId scope123 --scopeType ACCOUNT`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		destination := notifications.AiNotificationsDestinationUpdate{
			Name: updateDestinationName,
		}
		scope := notifications.AiNotificationsEntityScopeInput{
			ID:   updateDestinationScopeID,
			Type: notifications.AiNotificationsEntityScopeTypeInput(updateDestinationScopeType),
		}
		result, err := client.NRClient.Notifications.AiNotificationsUpdateDestinationWithContext(utils.SignalCtx, &updateDestinationAccountID, destination, updateDestinationDestinationId, &scope)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateDestination)

	CmdUpdateDestination.Flags().IntVar(&updateDestinationAccountID, "accountId", 0, "The account ID for the destination")
	CmdUpdateDestination.Flags().StringVar(&updateDestinationDestinationId, "destinationId", "", "The ID of the destination to update")
	CmdUpdateDestination.Flags().StringVar(&updateDestinationName, "name", "", "The name of the destination")
	CmdUpdateDestination.Flags().StringVar(&updateDestinationScopeID, "scopeId", "", "The ID of the entity scope")
	CmdUpdateDestination.Flags().StringVar(&updateDestinationScopeType, "scopeType", "", "The type of the entity scope (e.g. ACCOUNT, ORGANIZATION)")

	utils.LogIfError(CmdUpdateDestination.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdateDestination.MarkFlagRequired("destinationId"))
	utils.LogIfError(CmdUpdateDestination.MarkFlagRequired("name"))
	utils.LogIfError(CmdUpdateDestination.MarkFlagRequired("scopeId"))
	utils.LogIfError(CmdUpdateDestination.MarkFlagRequired("scopeType"))
}
