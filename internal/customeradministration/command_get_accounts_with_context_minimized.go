package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getAccountsWithContextMinimizedCursor                 string
	getAccountsWithContextMinimizedFilterIdEq             int
	getAccountsWithContextMinimizedFilterNameContains     string
	getAccountsWithContextMinimizedFilterOrganizationIdEq string
	getAccountsWithContextMinimizedSortDirection          string
	getAccountsWithContextMinimizedSortKey                string
)

var CmdGetAccountsWithContextMinimized = &cobra.Command{
	Use:   "getAccountsWithContextMinimized",
	Short: "Get a minimized list of accounts for an organization",
	Long:  "Retrieve a minimized collection of accounts filtered and sorted by the provided inputs.",
	Example: `newrelic customeradministration getAccountsWithContextMinimized --organizationIdEq my-org-id
newrelic customeradministration getAccountsWithContextMinimized --organizationIdEq my-org-id --nameContains myaccount`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationAccountFilterInput{
			ID: customeradministration.OrganizationAccountIdFilterInput{
				Eq: getAccountsWithContextMinimizedFilterIdEq,
			},
			Name: customeradministration.OrganizationAccountNameFilterInput{
				Contains: getAccountsWithContextMinimizedFilterNameContains,
			},
			OrganizationId: customeradministration.OrganizationAccountOrganizationIdFilterInput{
				Eq: getAccountsWithContextMinimizedFilterOrganizationIdEq,
			},
		}

		var sort []customeradministration.OrganizationAccountSortInput
		if cmd.Flags().Changed("sortDirection") || cmd.Flags().Changed("sortKey") {
			sort = []customeradministration.OrganizationAccountSortInput{
				{
					Direction: customeradministration.OrganizationAccountSortDirectionEnum(getAccountsWithContextMinimizedSortDirection),
					Key:       customeradministration.OrganizationAccountSortKeyEnum(getAccountsWithContextMinimizedSortKey),
				},
			}
		}

		result, err := client.NRClient.CustomerAdministration.GetAccountsWithContextMinimized(utils.SignalCtx, getAccountsWithContextMinimizedCursor, filter, sort)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetAccountsWithContextMinimized)

	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedCursor, "cursor", "", "Cursor for paginating through accounts")
	CmdGetAccountsWithContextMinimized.Flags().IntVar(&getAccountsWithContextMinimizedFilterIdEq, "idEq", 0, "Filter accounts by account ID (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedFilterNameContains, "nameContains", "", "Filter accounts by name (contains match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedFilterOrganizationIdEq, "organizationIdEq", "", "Filter accounts by organization ID (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedSortDirection, "sortDirection", "", "Sort direction for accounts (e.g. ASC, DESC)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedSortKey, "sortKey", "", "Sort key for accounts")
}
