package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteObfuscationExpressionAccountID int
	deleteObfuscationExpressionID        string
)

var CmdLogconfigurationsDeleteObfuscationExpression = &cobra.Command{
	Use:   "delete-obfuscation-expression",
	Short: "Delete a log obfuscation expression",
	Long:  `Delete a log obfuscation expression via the New Relic API.`,
	Example: `newrelic logconfigurations delete-obfuscation-expression --accountId 12345 --id abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.LogConfigurationsDeleteObfuscationExpressionWithContext(utils.SignalCtx, deleteObfuscationExpressionAccountID, deleteObfuscationExpressionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsDeleteObfuscationExpression)
	CmdLogconfigurationsDeleteObfuscationExpression.Flags().IntVar(&deleteObfuscationExpressionAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsDeleteObfuscationExpression.Flags().StringVar(&deleteObfuscationExpressionID, "id", "", "id")
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationExpression.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationExpression.MarkFlagRequired("id"))
}
