package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updatePrivateLocationDescription             string
	updatePrivateLocationGUID                    string
	updatePrivateLocationShared                  bool
	updatePrivateLocationVerifiedScriptExecution bool
)

var CmdUpdatePrivateLocation = &cobra.Command{
	Use:   "update-private-location",
	Short: "Update a Synthetics private location",
	Long:  "Update a Synthetics private location with the specified attributes.",
	Example: `newrelic synthetics update-private-location --guid <guid> --description "my location" --verifiedScriptExecution false
newrelic synthetics update-private-location --guid <guid> --shared true --verifiedScriptExecution true`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsUpdatePrivateLocationWithContext(
			utils.SignalCtx,
			updatePrivateLocationDescription,
			synthetics.EntityGUID(updatePrivateLocationGUID),
			updatePrivateLocationShared,
			updatePrivateLocationVerifiedScriptExecution,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdatePrivateLocation)

	CmdUpdatePrivateLocation.Flags().StringVar(&updatePrivateLocationGUID, "guid", "", "The unique entity GUID of the private location to update")
	CmdUpdatePrivateLocation.Flags().StringVar(&updatePrivateLocationDescription, "description", "", "A description of the private location")
	CmdUpdatePrivateLocation.Flags().BoolVar(&updatePrivateLocationShared, "shared", false, "Whether the private location is shared across the organization")
	CmdUpdatePrivateLocation.Flags().BoolVar(&updatePrivateLocationVerifiedScriptExecution, "verifiedScriptExecution", false, "Whether the private location requires a password for scripted monitors")

	utils.LogIfError(CmdUpdatePrivateLocation.MarkFlagRequired("guid"))
}
