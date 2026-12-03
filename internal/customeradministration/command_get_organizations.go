package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getOrganizationsCursor                  string
	getOrganizationsAccountIdEq             int
	getOrganizationsAuthDomainIdEq          string
	getOrganizationsCustomerIdEq            string
	getOrganizationsIdEq                    string
	getOrganizationsNameContains            string
	getOrganizationsNameEq                  string
)

var CmdCustomerAdministrationGetOrganizations = &cobra.Command{
	Use:   "get-organizations",
	Short: "Get customer organizations",
	Long:  `Get customer organizations via the New Relic API.`,
	Example: `# Get customer organizations
newrelic customeradministration get-organizations --cursor value

# Get with customer ID filter
newrelic customeradministration get-organizations --customerIdEq my-customer-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := customeradministration.OrganizationCustomerOrganizationFilterInput{}
		if getOrganizationsAccountIdEq != 0 {
			input.AccountID = customeradministration.OrganizationOrganizationAccountIdInputFilter{
				Eq: getOrganizationsAccountIdEq,
			}
		}
		if getOrganizationsAuthDomainIdEq != "" {
			input.AuthenticationDomainId = customeradministration.OrganizationOrganizationAuthenticationDomainIdInputFilter{
				Eq: getOrganizationsAuthDomainIdEq,
			}
		}
		if getOrganizationsCustomerIdEq != "" {
			input.CustomerId = customeradministration.OrganizationOrganizationCustomerIdInputFilter{
				Eq: getOrganizationsCustomerIdEq,
			}
		}
		if getOrganizationsIdEq != "" {
			input.ID = customeradministration.OrganizationOrganizationIdInputFilter{
				Eq: getOrganizationsIdEq,
			}
		}
		if getOrganizationsNameContains != "" || getOrganizationsNameEq != "" {
			input.Name = customeradministration.OrganizationOrganizationNameInputFilter{
				Contains: getOrganizationsNameContains,
				Eq:       getOrganizationsNameEq,
			}
		}
		result, err := client.NRClient.CustomerAdministration.GetOrganizationsWithContext(utils.SignalCtx, getOrganizationsCursor, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCustomerAdministrationGetOrganizations)
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsCursor, "cursor", "", "cursor")
	CmdCustomerAdministrationGetOrganizations.Flags().IntVar(&getOrganizationsAccountIdEq, "accountIdEq", 0, "Filter by account ID (exact match)")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsAuthDomainIdEq, "authDomainIdEq", "", "Filter by authentication domain ID (exact match)")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsCustomerIdEq, "customerIdEq", "", "Filter by customer ID (exact match)")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsIdEq, "idEq", "", "Filter by organization ID (exact match)")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsNameContains, "nameContains", "", "Filter by organization name (contains match)")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsNameEq, "nameEq", "", "Filter by organization name (exact match)")
	utils.LogIfError(CmdCustomerAdministrationGetOrganizations.MarkFlagRequired("cursor"))
}
