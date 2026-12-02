package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/notifications"
)

var (
	updateChannelAccountID int
	updateChannelChannelId string
	updateChannelName      string
)

var CmdUpdateChannel = &cobra.Command{
	Use:     "update-channel",
	Short:   "Update an existing AI notifications channel",
	Long:    "Update an existing AI notifications channel for the specified account.",
	Example: "newrelic ainotifications update-channel --accountId 12345 --channelId abc123 --destinationId dest456 --name my-channel --product IINT --type WEBHOOK",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		channel := notifications.AiNotificationsChannelUpdate{
			Name: updateChannelName,
		}
		result, err := client.NRClient.Notifications.AiNotificationsUpdateChannelWithContext(utils.SignalCtx, updateChannelAccountID, channel, updateChannelChannelId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateChannel)
	CmdUpdateChannel.Flags().IntVar(&updateChannelAccountID, "accountId", 0, "The account ID of the channel to update")
	CmdUpdateChannel.Flags().StringVar(&updateChannelChannelId, "channelId", "", "The ID of the channel to update")
	CmdUpdateChannel.Flags().StringVar(&updateChannelName, "name", "", "The name of the channel")
	utils.LogIfError(CmdUpdateChannel.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdateChannel.MarkFlagRequired("channelId"))
	utils.LogIfError(CmdUpdateChannel.MarkFlagRequired("name"))
}
