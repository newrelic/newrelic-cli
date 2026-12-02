package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/notifications"
)

var (
	createChannelAccountID     int
	createChannelDestinationId string
	createChannelName          string
	createChannelProduct       string
	createChannelType          string
)

var CmdCreateChannel = &cobra.Command{
	Use:     "create-channel",
	Short:   "Create a new AI notifications channel",
	Long:    "Create a new AI notifications channel for the given account and destination.",
	Example: `newrelic ainotifications create-channel --accountId 12345 --destinationId abc123 --name my-channel --product IINT --type WEBHOOK`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := notifications.AiNotificationsChannelInput{
			DestinationId: createChannelDestinationId,
			Name:          createChannelName,
			Product:       notifications.AiNotificationsProduct(createChannelProduct),
			Type:          notifications.AiNotificationsChannelType(createChannelType),
		}
		result, err := client.NRClient.Notifications.AiNotificationsCreateChannelWithContext(utils.SignalCtx, createChannelAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateChannel)
	CmdCreateChannel.Flags().IntVar(&createChannelAccountID, "accountId", 0, "The account ID to create the channel in")
	CmdCreateChannel.Flags().StringVar(&createChannelDestinationId, "destinationId", "", "The destination ID to associate with the channel")
	CmdCreateChannel.Flags().StringVar(&createChannelName, "name", "", "The name of the channel")
	CmdCreateChannel.Flags().StringVar(&createChannelProduct, "product", "", "The product for the channel (e.g. IINT, PD, SLACK, WEBHOOK, etc.)")
	CmdCreateChannel.Flags().StringVar(&createChannelType, "type", "", "The type of the channel (e.g. WEBHOOK, EMAIL, etc.)")
	utils.LogIfError(CmdCreateChannel.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateChannel.MarkFlagRequired("destinationId"))
	utils.LogIfError(CmdCreateChannel.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateChannel.MarkFlagRequired("product"))
	utils.LogIfError(CmdCreateChannel.MarkFlagRequired("type"))
}
