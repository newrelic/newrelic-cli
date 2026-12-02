package accountmanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/accountmanagement"
)

var (
	updateID   int
	updateName string
)

var CmdAccountManagementUpdateAccount = &cobra.Command{
	Use:   "update-account",
	Short: "Update accountmanagement",
	Long:  `Update accountmanagement via the New Relic API.`,
	Example: `# Update accountmanagement
newrelic accountmanagement update

# Update with --id
newrelic accountmanagement update --id 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := accountmanagement.AccountManagementUpdateInput{
			ID:   updateID,
			Name: updateName,
		}
		result, err := client.NRClient.AccountManagement.AccountManagementUpdateAccountWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAccountManagementUpdateAccount)
	CmdAccountManagementUpdateAccount.Flags().IntVar(&updateID, "id", 0, "the ID for the account being updated")
	CmdAccountManagementUpdateAccount.Flags().StringVar(&updateName, "name", "", "the new account name")
	utils.LogIfError(CmdAccountManagementUpdateAccount.MarkFlagRequired("id"))
	utils.LogIfError(CmdAccountManagementUpdateAccount.MarkFlagRequired("name"))
}
