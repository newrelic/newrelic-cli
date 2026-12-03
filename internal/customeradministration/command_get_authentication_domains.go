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
	getAuthenticationDomainsSortDirection string
	getAuthenticationDomainsSortKey       string
)

var CmdGetAuthenticationDomains = &cobra.Command{
	Use:   "getAuthenticationDomains",
	Short: "Get authentication domains for an organization",
	Long:  "Retrieve a collection of authentication domains filtered and sorted by the provided inputs.",
	Example: `newrelic customeradministration getAuthenticationDomains
newrelic customeradministration getAuthenticationDomains --sortDirection ASC --sortKey NAME`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationAuthenticationDomainFilterInput{}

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

	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsCursor, "cursor", "", "Cursor for paginating through authentication domains")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsSortDirection, "sortDirection", "", "Sort direction for authentication domains (e.g. ASC, DESC)")
	CmdGetAuthenticationDomains.Flags().StringVar(&getAuthenticationDomainsSortKey, "sortKey", "", "Sort key for authentication domains")
}
