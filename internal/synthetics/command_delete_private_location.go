package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var deletePrivateLocationGUID string

var CmdDeletePrivateLocation = &cobra.Command{
	Use:     "delete-private-location",
	Short:   "Delete a Synthetics private location",
	Long:    "Delete a Synthetics private location by its entity GUID.",
	Example: "newrelic synthetics delete-private-location --guid <privateLocationGUID>",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsDeletePrivateLocationWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(deletePrivateLocationGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDeletePrivateLocation)
	CmdDeletePrivateLocation.Flags().StringVarP(&deletePrivateLocationGUID, "guid", "g", "", "The entity GUID of the Synthetics private location to delete")
	utils.LogIfError(CmdDeletePrivateLocation.MarkFlagRequired("guid"))
}
