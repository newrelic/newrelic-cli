package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getProvider string
)

var CmdCloudGetLinkedAccounts = &cobra.Command{
	Use:   "get-linked-accounts",
	Short: "Get cloud",
	Long:  `Get cloud via the New Relic API.`,
	Example: `# Get cloud
newrelic cloud get

# Get with --provider
newrelic cloud get --provider value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Cloud.GetLinkedAccountsWithContext(utils.SignalCtx, getProvider)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCloudGetLinkedAccounts)
	CmdCloudGetLinkedAccounts.Flags().StringVar(&getProvider, "provider", "", "provider")
	utils.LogIfError(CmdCloudGetLinkedAccounts.MarkFlagRequired("provider"))
}
