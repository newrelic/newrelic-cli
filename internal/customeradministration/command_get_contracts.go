package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getContractsCursor          string
	getContractsCustomerIdEq    string
	getContractsOrganizationIdEq string
)

var CmdCustomerAdministrationGetContracts = &cobra.Command{
	Use:   "get-contracts",
	Short: "Get customer contracts",
	Long:  `Get customer contracts via the New Relic API.`,
	Example: `# Get customer contracts
newrelic customeradministration get-contracts --cursor value

# Get with customer ID filter
newrelic customeradministration get-contracts --customerIdEq my-customer-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := customeradministration.OrganizationCustomerContractFilterInput{}
		if getContractsCustomerIdEq != "" {
			input.CustomerId = customeradministration.OrganizationContractCustomerIdInputFilter{
				Eq: getContractsCustomerIdEq,
			}
		}
		if getContractsOrganizationIdEq != "" {
			input.OrganizationId = customeradministration.OrganizationContractOrganizationIdInputFilter{
				Eq: getContractsOrganizationIdEq,
			}
		}
		result, err := client.NRClient.CustomerAdministration.GetContractsWithContext(utils.SignalCtx, getContractsCursor, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCustomerAdministrationGetContracts)
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsCursor, "cursor", "", "cursor")
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsCustomerIdEq, "customerIdEq", "", "Filter by customer ID (exact match)")
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsOrganizationIdEq, "organizationIdEq", "", "Filter by organization ID (exact match)")
	utils.LogIfError(CmdCustomerAdministrationGetContracts.MarkFlagRequired("cursor"))
}
