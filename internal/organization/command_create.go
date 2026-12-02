package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/organization"
)

var (
	createOrganizationName      string
	createCustomerId            string
	createNewManagedAccountName string
	createRegionCode            string
	createSharedAccountId       int
	createLimitingRoleId        int
	createUseNewManagedAccount  bool
	createUseSharedAccount      bool
)

var CmdOrganizationCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a new New Relic organization",
	Long:  "Create a new New Relic organization with optional managed account and shared account configuration.",
	Example: `newrelic organization create --name "My Organization" --customerId "customer-123"
newrelic organization create --name "My Organization" --customerId "customer-123" --newManagedAccountName "Managed Acct" --regionCode "US01" --sharedAccountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		orgInput := organization.OrganizationCreateOrganizationInput{
			Name: createOrganizationName,
		}

		var newManagedAccountInput *organization.OrganizationNewManagedAccountInput
		if createUseNewManagedAccount {
			newManagedAccountInput = &organization.OrganizationNewManagedAccountInput{
				Name:       createNewManagedAccountName,
				RegionCode: organization.OrganizationRegionCodeEnum(createRegionCode),
			}
		}

		var sharedAccountInput *organization.OrganizationSharedAccountInput
		if createUseSharedAccount {
			sharedAccountInput = &organization.OrganizationSharedAccountInput{
				AccountID:      createSharedAccountId,
				LimitingRoleId: createLimitingRoleId,
			}
		}

		result, err := client.NRClient.Organization.OrganizationCreateWithContext(utils.SignalCtx, createCustomerId, newManagedAccountInput, orgInput, sharedAccountInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationCreate)

	CmdOrganizationCreate.Flags().StringVar(&createOrganizationName, "name", "", "Name of the organization to create")
	CmdOrganizationCreate.Flags().StringVar(&createCustomerId, "customerId", "", "Customer ID for the organization")
	CmdOrganizationCreate.Flags().StringVar(&createNewManagedAccountName, "newManagedAccountName", "", "Name of the new managed account (optional)")
	CmdOrganizationCreate.Flags().StringVar(&createRegionCode, "regionCode", "", "Region code for the new managed account (optional)")
	CmdOrganizationCreate.Flags().IntVar(&createSharedAccountId, "sharedAccountId", 0, "Account ID for the shared account (optional)")
	CmdOrganizationCreate.Flags().IntVar(&createLimitingRoleId, "limitingRoleId", 0, "Limiting role ID for the shared account (optional)")
	CmdOrganizationCreate.Flags().BoolVar(&createUseNewManagedAccount, "useNewManagedAccount", false, "Include a new managed account in the organization creation")
	CmdOrganizationCreate.Flags().BoolVar(&createUseSharedAccount, "useSharedAccount", false, "Include a shared account in the organization creation")

	utils.LogIfError(CmdOrganizationCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdOrganizationCreate.MarkFlagRequired("customerId"))
}
