package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateAccountID   int
	updateDescription string
	updateID          string
	updateName        string
	updateRegex       string
)

var CmdLogconfigurationsUpdateObfuscationExpression = &cobra.Command{
	Use:   "update-obfuscation-expression",
	Short: "Update logconfigurations",
	Long:  `Update logconfigurations via the New Relic API.`,
	Example: `# Update logconfigurations
newrelic logconfigurations update

# Update with --accountId
newrelic logconfigurations update --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsUpdateObfuscationExpressionInput{
			Description: updateDescription,
			ID:          updateID,
			Name:        updateName,
			Regex:       updateRegex,
		}
		result, err := client.NRClient.Logconfigurations.LogConfigurationsUpdateObfuscationExpressionWithContext(utils.SignalCtx, updateAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsUpdateObfuscationExpression)
	CmdLogconfigurationsUpdateObfuscationExpression.Flags().IntVar(&updateAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsUpdateObfuscationExpression.Flags().StringVar(&updateDescription, "description", "", "description of expression")
	CmdLogconfigurationsUpdateObfuscationExpression.Flags().StringVar(&updateID, "id", "", "expression Id")
	CmdLogconfigurationsUpdateObfuscationExpression.Flags().StringVar(&updateName, "name", "", "name of expression")
	CmdLogconfigurationsUpdateObfuscationExpression.Flags().StringVar(&updateRegex, "regex", "", "regex of expression")
	utils.LogIfError(CmdLogconfigurationsUpdateObfuscationExpression.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsUpdateObfuscationExpression.MarkFlagRequired("id"))
}
