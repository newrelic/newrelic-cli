package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getContractsCursor         string
	getContractsCustomerIdEq   string
	getContractsOrganizationEq string
)

var CmdCustomerAdministrationGetContracts = &cobra.Command{
	Use:   "get-contracts",
	Short: "Get customeradministration contracts",
	Long:  `Get customeradministration contracts via the New Relic API.`,
	Example: `# Get customeradministration contracts
newrelic customeradministration get-contracts --cursor value

# Get with customer id filter
newrelic customeradministration get-contracts --cursor value --customerIdEq some-customer-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := customeradministration.OrganizationCustomerContractFilterInput{}
		if getContractsCustomerIdEq != "" {
			nested := customeradministration.OrganizationContractCustomerIdInputFilter{}
			nested.Eq = getContractsCustomerIdEq
			input.CustomerId = nested
		}
		if getContractsOrganizationEq != "" {
			nested := customeradministration.OrganizationContractOrganizationIdInputFilter{}
			nested.Eq = getContractsOrganizationEq
			input.OrganizationId = nested
		}
		result, err := client.NRClient.CustomerAdministration.GetContractsWithContext(utils.SignalCtx, getContractsCursor, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCustomerAdministrationGetContracts)
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsCursor, "cursor", "", "cursor")
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsCustomerIdEq, "customerIdEq", "", "performs an equals operation on customer id")
	CmdCustomerAdministrationGetContracts.Flags().StringVar(&getContractsOrganizationEq, "organizationIdEq", "", "performs an equals operation on organization id")
	utils.LogIfError(CmdCustomerAdministrationGetContracts.MarkFlagRequired("cursor"))
}
