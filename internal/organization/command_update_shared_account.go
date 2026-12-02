package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/organization"
)

var (
	updateID                         string
	updateLimitingDataAccessPolicyId string
	updateLimitingRoleId             int
)

var CmdOrganizationUpdateSharedAccount = &cobra.Command{
	Use:   "update-shared-account",
	Short: "Update organization",
	Long:  `Update organization via the New Relic API.`,
	Example: `# Update organization
newrelic organization update

# Update with --id
newrelic organization update --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := organization.OrganizationUpdateSharedAccountInput{
			ID:                         updateID,
			LimitingDataAccessPolicyId: updateLimitingDataAccessPolicyId,
			LimitingRoleId:             updateLimitingRoleId,
		}
		result, err := client.NRClient.Organization.OrganizationUpdateSharedAccountWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationUpdateSharedAccount)
	CmdOrganizationUpdateSharedAccount.Flags().StringVar(&updateID, "id", "", "the id of the account share to be updated")
	CmdOrganizationUpdateSharedAccount.Flags().StringVar(&updateLimitingDataAccessPolicyId, "limitingDataAccessPolicyId", "", "the id of the limiting data access policy. Use 'null' to remove a data access policy id from the account share")
	CmdOrganizationUpdateSharedAccount.Flags().IntVar(&updateLimitingRoleId, "limitingRoleId", 0, "the id of the limiting role to be updated")
	utils.LogIfError(CmdOrganizationUpdateSharedAccount.MarkFlagRequired("id"))
	utils.LogIfError(CmdOrganizationUpdateSharedAccount.MarkFlagRequired("limitingRoleId"))
}
