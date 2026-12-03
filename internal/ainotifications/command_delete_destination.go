package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/notifications"
)

var (
	deleteDestinationAccountID int
	deleteDestinationId        string
	deleteDestinationScopeID   string
	deleteDestinationScopeType string
)

var CmdNotificationsDeleteDestination = &cobra.Command{
	Use:   "delete-destination",
	Short: "Delete an AI notifications destination",
	Long:  `Delete an AI notifications destination via the New Relic API.`,
	Example: `newrelic ainotifications delete-destination --accountId 12345 --destinationId dest456 --id scope123 --type ACCOUNT`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := deleteDestinationAccountID
		scope := notifications.AiNotificationsEntityScopeInput{
			ID:   deleteDestinationScopeID,
			Type: notifications.AiNotificationsEntityScopeTypeInput(deleteDestinationScopeType),
		}
		result, err := client.NRClient.Notifications.AiNotificationsDeleteDestinationWithContext(utils.SignalCtx, &accountID, deleteDestinationId, &scope)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdNotificationsDeleteDestination)
	CmdNotificationsDeleteDestination.Flags().IntVar(&deleteDestinationAccountID, "accountId", 0, "accountId")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteDestinationId, "destinationId", "", "destinationId")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteDestinationScopeID, "id", "", "id")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteDestinationScopeType, "type", "", "type (one of: ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("destinationId"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("id"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("type"))
}
