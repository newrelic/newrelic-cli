package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getAccountsWithContextMinimizedCursor           string
	getAccountsWithContextMinimizedIdEq             string
	getAccountsWithContextMinimizedNameContains     string
	getAccountsWithContextMinimizedOrganizationIdEq string
	getAccountsWithContextMinimizedSharingModeEq    string
	getAccountsWithContextMinimizedStatusEq         string
	getAccountsWithContextMinimizedSortDirection    string
	getAccountsWithContextMinimizedSortKey          string
)

var CmdGetAccountsWithContextMinimized = &cobra.Command{
	Use:   "getAccountsWithContextMinimized",
	Short: "Get accounts (minimized) with context",
	Long:  "Retrieve a minimized collection of accounts for the current organization using context-aware pagination and filtering.",
	Example: `newrelic customeradministration getAccountsWithContextMinimized --organizationIdEq my-org-id
newrelic customeradministration getAccountsWithContextMinimized --organizationIdEq my-org-id --nameContains myaccount`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationAccountFilterInput{}

		if cmd.Flags().Changed("idEq") {
			filter.ID = customeradministration.OrganizationAccountIdFilterInput{}
		}

		if cmd.Flags().Changed("nameContains") {
			filter.Name = customeradministration.OrganizationAccountNameFilterInput{
				Contains: getAccountsWithContextMinimizedNameContains,
			}
		}

		if cmd.Flags().Changed("organizationIdEq") {
			filter.OrganizationId = customeradministration.OrganizationAccountOrganizationIdFilterInput{
				Eq: getAccountsWithContextMinimizedOrganizationIdEq,
			}
		}

		if cmd.Flags().Changed("sharingModeEq") {
			filter.SharingMode = customeradministration.OrganizationAccountSharingModeFilterInput{}
		}

		if cmd.Flags().Changed("statusEq") {
			filter.Status = customeradministration.OrganizationAccountStatusFilterInput{
				Eq: customeradministration.OrganizationAccountStatus(getAccountsWithContextMinimizedStatusEq),
			}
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

	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedCursor, "cursor", "", "Cursor for paginating results")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedIdEq, "idEq", "", "Filter by account ID (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedNameContains, "nameContains", "", "Filter by account name (contains)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedOrganizationIdEq, "organizationIdEq", "", "Filter by organization ID (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedSharingModeEq, "sharingModeEq", "", "Filter by sharing mode (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedStatusEq, "statusEq", "", "Filter by account status (exact match)")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedSortDirection, "sortDirection", "", "Sort direction for results")
	CmdGetAccountsWithContextMinimized.Flags().StringVar(&getAccountsWithContextMinimizedSortKey, "sortKey", "", "Sort key for results")
}
