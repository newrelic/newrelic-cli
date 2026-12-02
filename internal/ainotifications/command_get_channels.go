package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getChannelsAccountID int
	getChannelsCursor    string
)

var CmdGetChannels = &cobra.Command{
	Use:   "get-channels",
	Short: "Get New Relic notifications channels",
	Long:  "Get New Relic notifications channels for the given account.",
	Example: `newrelic ainotifications get-channels --accountId 12345
newrelic ainotifications get-channels --accountId 12345 --cursor abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		var cursor *string
		if cmd.Flags().Changed("cursor") {
			cursor = &getChannelsCursor
		}
		result, err := client.NRClient.Notifications.GetChannelsWithContext(utils.SignalCtx, getChannelsAccountID, cursor, nil, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetChannels)
	CmdGetChannels.Flags().IntVar(&getChannelsAccountID, "accountId", 0, "The account ID to retrieve channels for")
	CmdGetChannels.Flags().StringVar(&getChannelsCursor, "cursor", "", "The cursor for pagination")
	utils.LogIfError(CmdGetChannels.MarkFlagRequired("accountId"))
}
