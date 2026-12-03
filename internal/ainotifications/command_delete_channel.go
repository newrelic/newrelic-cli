package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteAccountID int
	deleteChannelId string
)

var CmdNotificationsDeleteChannel = &cobra.Command{
	Use:   "delete-channel",
	Short: "Delete notifications",
	Long:  `Delete notifications via the New Relic API.`,
	Example: `# Delete notifications
newrelic ainotifications delete

# Delete with --accountId
newrelic ainotifications delete --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Notifications.AiNotificationsDeleteChannelWithContext(utils.SignalCtx, deleteAccountID, deleteChannelId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdNotificationsDeleteChannel)
	CmdNotificationsDeleteChannel.Flags().IntVar(&deleteAccountID, "accountId", 0, "accountId")
	CmdNotificationsDeleteChannel.Flags().StringVar(&deleteChannelId, "channelId", "", "channelId")
	utils.LogIfError(CmdNotificationsDeleteChannel.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdNotificationsDeleteChannel.MarkFlagRequired("channelId"))
}
