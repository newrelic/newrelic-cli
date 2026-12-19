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

var CmdLogconfigurationsDeleteObfuscationExpression = &cobra.Command{
	Use:   "delete-obfuscation-expression",
	Short: "Delete logconfigurations",
	Long: `Delete logconfigurations via the New Relic API.`,
	Example: `# Delete logconfigurations
newrelic logconfigurations delete

# Delete with --accountId
newrelic logconfigurations delete --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.LogConfigurationsDeleteObfuscationExpressionWithContext(utils.SignalCtx, deleteAccountID, deleteID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsDeleteObfuscationExpression)
	CmdLogconfigurationsDeleteObfuscationExpression.Flags().IntVar(&deleteAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsDeleteObfuscationExpression.Flags().StringVar(&deleteID, "id", "", "id")
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationExpression.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationExpression.MarkFlagRequired("id"))
}
