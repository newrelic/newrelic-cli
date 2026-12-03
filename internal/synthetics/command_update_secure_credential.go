package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateSecureCredentialAccountID   int
	updateSecureCredentialDescription string
	updateSecureCredentialKey         string
	updateSecureCredentialValue       string
)

var CmdUpdateSecureCredential = &cobra.Command{
	Use:   "update-secure-credential",
	Short: "Update an existing Synthetics secure credential",
	Long:  "Update an existing Synthetics secure credential in the specified New Relic account.",
	Example: `newrelic synthetics update-secure-credential --accountId 12345 --key MY_KEY --value newSecret
newrelic synthetics update-secure-credential --accountId 12345 --key MY_KEY --value newSecret --description "Updated API key"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsUpdateSecureCredentialWithContext(
			utils.SignalCtx,
			updateSecureCredentialAccountID,
			updateSecureCredentialDescription,
			updateSecureCredentialKey,
			synthetics.SecureValue(updateSecureCredentialValue),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateSecureCredential)

	CmdUpdateSecureCredential.Flags().IntVar(&updateSecureCredentialAccountID, "accountId", 0, "The account ID where the secure credential exists")
	CmdUpdateSecureCredential.Flags().StringVar(&updateSecureCredentialDescription, "description", "", "The description of the secure credential")
	CmdUpdateSecureCredential.Flags().StringVar(&updateSecureCredentialKey, "key", "", "The unique key identifier of the secure credential")
	CmdUpdateSecureCredential.Flags().StringVar(&updateSecureCredentialValue, "value", "", "The new value of the secure credential")

	utils.LogIfError(CmdUpdateSecureCredential.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdateSecureCredential.MarkFlagRequired("key"))
	utils.LogIfError(CmdUpdateSecureCredential.MarkFlagRequired("value"))
}
