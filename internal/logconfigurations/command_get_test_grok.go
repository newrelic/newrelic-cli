package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getTestGrokAccountID int
	getTestGrokGrok      string
	getTestGrokLogLines  []string
)

var CmdLogconfigurationsGetTestGrok = &cobra.Command{
	Use:   "get-test-grok",
	Short: "Test a Grok pattern against log lines",
	Long:  `Test a Grok pattern against a list of log lines via the New Relic API.`,
	Example: `newrelic logconfigurations get-test-grok --accountId 12345 --grok "%{COMMONAPACHELOG}" --logLines "127.0.0.1 - frank [10/Oct/2000:13:55:36 -0700] \"GET /apache_pb.gif HTTP/1.0\" 200 2326"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetTestGrokWithContext(utils.SignalCtx, getTestGrokAccountID, getTestGrokGrok, getTestGrokLogLines)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetTestGrok)
	CmdLogconfigurationsGetTestGrok.Flags().IntVar(&getTestGrokAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsGetTestGrok.Flags().StringVar(&getTestGrokGrok, "grok", "", "grok")
	CmdLogconfigurationsGetTestGrok.Flags().StringSliceVar(&getTestGrokLogLines, "logLines", nil, "logLines")
	utils.LogIfError(CmdLogconfigurationsGetTestGrok.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsGetTestGrok.MarkFlagRequired("grok"))
}
