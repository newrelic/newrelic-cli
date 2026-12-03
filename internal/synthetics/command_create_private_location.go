package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	privateLocationName           string
	privateLocationDescription    string
	privateLocationShared         bool
	privateLocationVerifiedScript bool
)

var CmdCreatePrivateLocation = &cobra.Command{
	Use:   "create-private-location",
	Short: "Create a New Relic Synthetics private location",
	Long:  "Create a New Relic Synthetics private location in the specified account.",
	Example: `newrelic synthetics create-private-location --name my-location --description "My private location" --verifiedScriptExecution false
newrelic synthetics create-private-location --name my-location --shared true --verifiedScriptExecution true`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		result, err := client.NRClient.Synthetics.SyntheticsCreatePrivateLocationWithContext(
			utils.SignalCtx,
			accountID,
			privateLocationDescription,
			privateLocationName,
			privateLocationShared,
			privateLocationVerifiedScript,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreatePrivateLocation)

	CmdCreatePrivateLocation.Flags().StringVarP(&privateLocationName, "name", "n", "", "The name of the private location")
	CmdCreatePrivateLocation.Flags().StringVarP(&privateLocationDescription, "description", "d", "", "A description of the private location")
	CmdCreatePrivateLocation.Flags().BoolVar(&privateLocationShared, "shared", false, "Whether the private location is shared across the organization")
	CmdCreatePrivateLocation.Flags().BoolVar(&privateLocationVerifiedScript, "verifiedScriptExecution", false, "Whether the private location requires a password for scripted monitors")

	utils.LogIfError(CmdCreatePrivateLocation.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreatePrivateLocation.MarkFlagRequired("verifiedScriptExecution"))
}
