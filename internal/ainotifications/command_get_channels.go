package ainotifications

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getChannelsAccountID int
)

var CmdGetChannels = &cobra.Command{
	Use:     "get-channels",
	Short:   "Get AI notifications channels",
	Long:    "Get AI notifications channels for the specified account.",
	Example: `newrelic ainotifications get-channels --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Notifications.GetChannelsWithContext(utils.SignalCtx, getChannelsAccountID, nil, nil, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetChannels)

	CmdGetChannels.Flags().IntVar(&getChannelsAccountID, "accountId", 0, "The account ID to retrieve channels for")

	utils.LogIfError(CmdGetChannels.MarkFlagRequired("accountId"))
}
