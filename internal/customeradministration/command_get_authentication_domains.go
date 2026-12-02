package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getAuthenticationDomainsCursor        string
	getAuthenticationDomainsIdEq          string
	getAuthenticationDomainsNameContains  string
	getAuthenticationDomainsSortDirection string
	getAuthenticationDomainsSortKey       string
)

var CmdGetAuthenticationDomains = &cobra.Command{
	Use:   "getAuthenticationDomains",
	Short: "Get authentication domains",
	Long:  "Retrieve a collection of authentication domains for the current organization.",
	Example: `newrelic customeradministration getAuthenticationDomains
newrelic customeradministration getAuthenticationDomains --nameContains myDomain --sortDirection ASC`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationAuthenticationDomainFilterInput{}

		if cmd.Flags().Changed("idEq") {
			filter.ID = &customeradministration.OrganizationIdInput{
				Eq: getAuthenticationDomainsIdEq,
			}
		}

		if cmd.Flags().Changed("nameContains") {
			filter.Name = &customeradministration.OrganizationNameInput{
				Contains: getAuthenticationDomainsNameContains,
			}
		}

		var sort []customeradministration.OrganizationAuthenticationDomainSortInput
		if cmd.Flags().Changed("sortDirection") || cmd.Flags().Changed("sortKey") {
			sort = []customeradministration.OrganizationAuthenticationDomainSortInput{
				{
					Direction: customeradministration.OrganizationSortDirectionEnum(getAuthenticationDomainsSortDirection),
					Key:       customeradministration.OrganizationSortKeyEnum(getAuthenticationDomainsSortKey),
				},
			}
		}

		result, err := client.NRClient.CustomerAdministration.GetAuthenticationDomainsWithContext(utils.SignalCtx, getAuthenticationDomainsCursor, filter, sort)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetAuthenticationDomains)

	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsCursor, "cursor", "", "Cursor for paginating results")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsIdEq, "idEq", "", "Filter by authentication domain ID (exact match)")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsNameContains, "nameContains", "", "Filter by authentication domain name (contains)")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsSortDirection, "sortDirection", "", "Sort direction for results")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsSortKey, "sortKey", "", "Sort key for results")
}
