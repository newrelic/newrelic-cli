package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var purgePrivateLocationGUID string

var CmdPurgePrivateLocationQueue = &cobra.Command{
	Use:     "purge-private-location-queue",
	Short:   "Purge the job queue for a Synthetics private location",
	Long:    "Purge the job queue for a specified Synthetics private location by its entity GUID.",
	Example: "newrelic synthetics purge-private-location-queue --guid <privateLocationGUID>",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsPurgePrivateLocationQueueWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(purgePrivateLocationGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPurgePrivateLocationQueue)
	CmdPurgePrivateLocationQueue.Flags().StringVarP(&purgePrivateLocationGUID, "guid", "g", "", "The entity GUID of the private location whose job queue should be purged")
	utils.LogIfError(CmdPurgePrivateLocationQueue.MarkFlagRequired("guid"))
}
