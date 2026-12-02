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
	deleteID                   string
	deleteType                 string
)

var CmdNotificationsDeleteDestination = &cobra.Command{
	Use:   "delete-destination",
	Short: "Delete an AI notifications destination",
	Long:  `Delete an AI notifications destination via the New Relic API.`,
	Example: `# Delete a destination
newrelic ainotifications delete-destination --accountId 123 --destinationId abc --id scope123 --type ACCOUNT`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		scope := notifications.AiNotificationsEntityScopeInput{
			ID:   deleteID,
			Type: notifications.AiNotificationsEntityScopeTypeInput(deleteType),
		}
		result, err := client.NRClient.Notifications.AiNotificationsDeleteDestinationWithContext(utils.SignalCtx, &deleteDestinationAccountID, deleteDestinationId, &scope)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdNotificationsDeleteDestination)
	CmdNotificationsDeleteDestination.Flags().IntVar(&deleteDestinationAccountID, "accountId", 0, "accountId")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteDestinationId, "destinationId", "", "destinationId")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteID, "id", "", "id")
	CmdNotificationsDeleteDestination.Flags().StringVar(&deleteType, "type", "", "type (one of: ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("destinationId"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("id"))
	utils.LogIfError(CmdNotificationsDeleteDestination.MarkFlagRequired("type"))
}
