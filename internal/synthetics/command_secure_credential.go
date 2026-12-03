package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	secureCredentialKey         string
	secureCredentialValue       string
	secureCredentialDescription string
)

var CmdSecureCredentialCreate = &cobra.Command{
	Use:     "create-secure-credential",
	Short:   "Create a New Relic Synthetics secure credential",
	Long:    "Create a New Relic Synthetics secure credential for the current account.",
	Example: `newrelic synthetics create-secure-credential --key MY_KEY --value MY_SECRET --description "My secure credential"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()
		result, err := client.NRClient.Synthetics.SyntheticsCreateSecureCredentialWithContext(
			utils.SignalCtx,
			accountID,
			secureCredentialDescription,
			secureCredentialKey,
			synthetics.SecureValue(secureCredentialValue),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSecureCredentialCreate)

	CmdSecureCredentialCreate.Flags().StringVarP(&secureCredentialKey, "key", "k", "", "The key name of the secure credential")
	CmdSecureCredentialCreate.Flags().StringVarP(&secureCredentialValue, "value", "v", "", "The value of the secure credential")
	CmdSecureCredentialCreate.Flags().StringVarP(&secureCredentialDescription, "description", "d", "", "A description of the secure credential")

	utils.LogIfError(CmdSecureCredentialCreate.MarkFlagRequired("key"))
	utils.LogIfError(CmdSecureCredentialCreate.MarkFlagRequired("value"))
}
