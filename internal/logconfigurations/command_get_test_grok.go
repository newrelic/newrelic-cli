package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
	getGrok string
	getLogLines []string
)

var CmdLogconfigurationsGetTestGrok = &cobra.Command{
	Use:   "get-test-grok",
	Short: "Get logconfigurations",
	Long: `Get logconfigurations via the New Relic API.`,
	Example: `# Get logconfigurations
newrelic logconfigurations get

# Get with --accountId
newrelic logconfigurations get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetTestGrokWithContext(utils.SignalCtx, getAccountID, getGrok, getLogLines)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetTestGrok)
	CmdLogconfigurationsGetTestGrok.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsGetTestGrok.Flags().StringVar(&getGrok, "grok", "", "grok")
	CmdLogconfigurationsGetTestGrok.Flags().StringSliceVar(&getLogLines, "logLines", nil, "logLines")
	utils.LogIfError(CmdLogconfigurationsGetTestGrok.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsGetTestGrok.MarkFlagRequired("grok"))
}
