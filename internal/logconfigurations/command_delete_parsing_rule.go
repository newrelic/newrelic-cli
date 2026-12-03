package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteParsingRuleAccountID int
	deleteParsingRuleID        string
)

var CmdLogconfigurationsDeleteParsingRule = &cobra.Command{
	Use:   "delete-parsing-rule",
	Short: "Delete a log parsing rule",
	Long:  `Delete a log parsing rule via the New Relic API.`,
	Example: `newrelic logconfigurations delete-parsing-rule --accountId 12345 --id abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.LogConfigurationsDeleteParsingRuleWithContext(utils.SignalCtx, deleteParsingRuleAccountID, deleteParsingRuleID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsDeleteParsingRule)
	CmdLogconfigurationsDeleteParsingRule.Flags().IntVar(&deleteParsingRuleAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsDeleteParsingRule.Flags().StringVar(&deleteParsingRuleID, "id", "", "id")
	utils.LogIfError(CmdLogconfigurationsDeleteParsingRule.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsDeleteParsingRule.MarkFlagRequired("id"))
}
