package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	createAccountID   int
	createDescription string
	createName        string
	createRegex       string
)

var CmdLogconfigurationsCreateObfuscationExpression = &cobra.Command{
	Use:   "create-obfuscation-expression",
	Short: "Create logconfigurations",
	Long:  `Create logconfigurations via the New Relic API.`,
	Example: `# Create logconfigurations
newrelic logconfigurations create

# Create with --accountId
newrelic logconfigurations create --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsCreateObfuscationExpressionInput{
			Description: createDescription,
			Name:        createName,
			Regex:       createRegex,
		}
		result, err := client.NRClient.Logconfigurations.LogConfigurationsCreateObfuscationExpressionWithContext(utils.SignalCtx, createAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsCreateObfuscationExpression)
	CmdLogconfigurationsCreateObfuscationExpression.Flags().IntVar(&createAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsCreateObfuscationExpression.Flags().StringVar(&createDescription, "description", "", "description of expression")
	CmdLogconfigurationsCreateObfuscationExpression.Flags().StringVar(&createName, "name", "", "name of expression")
	CmdLogconfigurationsCreateObfuscationExpression.Flags().StringVar(&createRegex, "regex", "", "regex of expression")
	utils.LogIfError(CmdLogconfigurationsCreateObfuscationExpression.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsCreateObfuscationExpression.MarkFlagRequired("name"))
	utils.LogIfError(CmdLogconfigurationsCreateObfuscationExpression.MarkFlagRequired("regex"))
}
