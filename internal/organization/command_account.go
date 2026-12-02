package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/organization"
)

var (
	accountID string
)

var CmdOrganizationAccount = &cobra.Command{
	Use:   "account",
	Short: "Account organization",
	Long:  `Account organization via the New Relic API.`,
	Example: `# Account organization
newrelic organization account

# Account with --id
newrelic organization account --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := organization.OrganizationRevokeSharedAccountInput{
			ID: accountID,
		}
		result, err := client.NRClient.Organization.OrganizationRevokeSharedAccountWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationAccount)
	CmdOrganizationAccount.Flags().StringVar(&accountID, "id", "", "the id of the account share to be revoked")
	utils.LogIfError(CmdOrganizationAccount.MarkFlagRequired("id"))
}
