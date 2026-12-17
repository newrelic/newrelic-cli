package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteAccountID int
	deleteID string
)

var CmdLogconfigurationsDeleteParsingRule = &cobra.Command{
	Use:   "delete-parsing-rule",
	Short: "Delete logconfigurations",
	Long: `Delete logconfigurations via the New Relic API.`,
	Example: `# Delete logconfigurations
newrelic logconfigurations delete

# Delete with --accountId
newrelic logconfigurations delete --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.LogConfigurationsDeleteParsingRuleWithContext(utils.SignalCtx, deleteAccountID, deleteID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsDeleteParsingRule)
	CmdLogconfigurationsDeleteParsingRule.Flags().IntVar(&deleteAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsDeleteParsingRule.Flags().StringVar(&deleteID, "id", "", "id")
	utils.LogIfError(CmdLogconfigurationsDeleteParsingRule.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsDeleteParsingRule.MarkFlagRequired("id"))
}
