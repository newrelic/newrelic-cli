package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/notifications"
)

var (
	createDestinationAccountID int
	createDestinationName      string
	createDestinationType      string
)

var CmdCreateDestination = &cobra.Command{
	Use:     "create-destination",
	Short:   "Create a new AI notifications destination",
	Long:    "Create a new AI notifications destination for the specified account.",
	Example: `newrelic ainotifications create-destination --accountId 12345 --name my-destination --type WEBHOOK`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := createDestinationAccountID
		input := notifications.AiNotificationsDestinationInput{
			Name: createDestinationName,
			Type: notifications.AiNotificationsDestinationType(createDestinationType),
		}
		result, err := client.NRClient.Notifications.AiNotificationsCreateDestinationWithContext(utils.SignalCtx, &accountID, input, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateDestination)

	CmdCreateDestination.Flags().IntVar(&createDestinationAccountID, "accountId", 0, "The account ID")
	CmdCreateDestination.Flags().StringVar(&createDestinationName, "name", "", "The name of the destination")
	CmdCreateDestination.Flags().StringVar(&createDestinationType, "type", "", "The type of the destination (e.g. WEBHOOK, EMAIL, SERVICENOW_INCIDENTS)")

	utils.LogIfError(CmdCreateDestination.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateDestination.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateDestination.MarkFlagRequired("type"))
}
