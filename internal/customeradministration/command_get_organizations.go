package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getOrganizationsCursor                   string
	getOrganizationsAccountIdEq              int
	getOrganizationsAuthenticationDomainIdEq string
	getOrganizationsCustomerIdEq             string
	getOrganizationsIdEq                     string
	getOrganizationsNameContains             string
	getOrganizationsNameEq                   string
)

var CmdCustomerAdministrationGetOrganizations = &cobra.Command{
	Use:   "get-organizations",
	Short: "Get customeradministration organizations",
	Long:  `Get customeradministration organizations via the New Relic API.`,
	Example: `# Get customeradministration organizations
newrelic customeradministration get-organizations --cursor value

# Get with customer ID filter
newrelic customeradministration get-organizations --cursor value --customerIdEq my-customer-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := customeradministration.OrganizationCustomerOrganizationFilterInput{}
		if getOrganizationsAccountIdEq != 0 {
			nested := customeradministration.OrganizationOrganizationAccountIdInputFilter{}
			nested.Eq = getOrganizationsAccountIdEq
			input.AccountID = nested
		}
		if getOrganizationsAuthenticationDomainIdEq != "" {
			nested := customeradministration.OrganizationOrganizationAuthenticationDomainIdInputFilter{}
			nested.Eq = getOrganizationsAuthenticationDomainIdEq
			input.AuthenticationDomainId = nested
		}
		if getOrganizationsCustomerIdEq != "" {
			nested := customeradministration.OrganizationOrganizationCustomerIdInputFilter{}
			nested.Eq = getOrganizationsCustomerIdEq
			input.CustomerId = nested
		}
		if getOrganizationsIdEq != "" {
			nested := customeradministration.OrganizationOrganizationIdInputFilter{}
			nested.Eq = getOrganizationsIdEq
			input.ID = nested
		}
		if getOrganizationsNameContains != "" || getOrganizationsNameEq != "" {
			nested := customeradministration.OrganizationOrganizationNameInputFilter{}
			nested.Contains = getOrganizationsNameContains
			nested.Eq = getOrganizationsNameEq
			input.Name = nested
		}
		result, err := client.NRClient.CustomerAdministration.GetOrganizationsWithContext(utils.SignalCtx, getOrganizationsCursor, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCustomerAdministrationGetOrganizations)
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsCursor, "cursor", "", "cursor")
	CmdCustomerAdministrationGetOrganizations.Flags().IntVar(&getOrganizationsAccountIdEq, "accountIdEq", 0, "performs an equals operation on account id")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsAuthenticationDomainIdEq, "authenticationDomainIdEq", "", "performs an equals operation on authentication domain id")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsCustomerIdEq, "customerIdEq", "", "performs an equals operation on customer id")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsIdEq, "idEq", "", "performs an equals operation on organization id")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsNameContains, "nameContains", "", "performs a contains operation on organization name")
	CmdCustomerAdministrationGetOrganizations.Flags().StringVar(&getOrganizationsNameEq, "nameEq", "", "performs an equals operation on organization name")
	utils.LogIfError(CmdCustomerAdministrationGetOrganizations.MarkFlagRequired("cursor"))
}
