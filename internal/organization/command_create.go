package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/organization"
)

var (
	createCustomerId           string
	createOrgName              string
	createManagedAccountName   string
	createManagedAccountRegion string
	createSharedAccountId      int
	createSharedAccountRoleId  int
	createUseManagedAccount    bool
	createUseSharedAccount     bool
)

var CmdOrganizationCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a new New Relic organization",
	Long:  "Create a new New Relic organization with the specified name and optional managed account or shared account settings.",
	Example: `newrelic organization create --customerId abc123 --name "My Organization"
newrelic organization create --customerId abc123 --name "My Organization" --sharedAccountId 12345678 --limitingRoleId 0`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		orgInput := organization.OrganizationCreateOrganizationInput{
			Name: createOrgName,
		}

		var managedAccountInput *organization.OrganizationNewManagedAccountInput
		if createUseManagedAccount {
			managedAccountInput = &organization.OrganizationNewManagedAccountInput{
				Name:       createManagedAccountName,
				RegionCode: organization.OrganizationRegionCodeEnum(createManagedAccountRegion),
			}
		}

		var sharedAccountInput *organization.OrganizationSharedAccountInput
		if createUseSharedAccount {
			sharedAccountInput = &organization.OrganizationSharedAccountInput{
				AccountID:      createSharedAccountId,
				LimitingRoleId: createSharedAccountRoleId,
			}
		}

		result, err := client.NRClient.Organization.OrganizationCreateWithContext(utils.SignalCtx, createCustomerId, managedAccountInput, orgInput, sharedAccountInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationCreate)

	CmdOrganizationCreate.Flags().StringVar(&createCustomerId, "customerId", "", "The customer ID for the organization")
	CmdOrganizationCreate.Flags().StringVar(&createOrgName, "name", "", "The name of the organization")
	CmdOrganizationCreate.Flags().BoolVar(&createUseManagedAccount, "newManagedAccount", false, "Whether to create a new managed account")
	CmdOrganizationCreate.Flags().StringVar(&createManagedAccountName, "managedAccountName", "", "The name of the new managed account")
	CmdOrganizationCreate.Flags().StringVar(&createManagedAccountRegion, "regionCode", "", "The region code for the new managed account")
	CmdOrganizationCreate.Flags().BoolVar(&createUseSharedAccount, "sharedAccount", false, "Whether to attach a shared account")
	CmdOrganizationCreate.Flags().IntVar(&createSharedAccountId, "accountId", 0, "The account ID for the shared account")
	CmdOrganizationCreate.Flags().IntVar(&createSharedAccountRoleId, "limitingRoleId", 0, "The limiting role ID for the shared account")

	utils.LogIfError(CmdOrganizationCreate.MarkFlagRequired("customerId"))
	utils.LogIfError(CmdOrganizationCreate.MarkFlagRequired("name"))
}
