package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteSecureCredentialAccountID int
	deleteSecureCredentialKey       string
)

var CmdSecureCredentialDelete = &cobra.Command{
	Use:     "secure-credential-delete",
	Short:   "Delete a Synthetics secure credential",
	Long:    "Delete an existing Synthetics secure credential from the specified account.",
	Example: "newrelic synthetics secure-credential-delete --accountId 12345 --key MY_CREDENTIAL_KEY",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsDeleteSecureCredentialWithContext(
			utils.SignalCtx,
			deleteSecureCredentialAccountID,
			deleteSecureCredentialKey,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSecureCredentialDelete)

	CmdSecureCredentialDelete.Flags().IntVar(&deleteSecureCredentialAccountID, "accountId", 0, "The account ID from which to delete the secure credential")
	CmdSecureCredentialDelete.Flags().StringVar(&deleteSecureCredentialKey, "key", "", "The key of the secure credential to delete")

	utils.LogIfError(CmdSecureCredentialDelete.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdSecureCredentialDelete.MarkFlagRequired("key"))
}
