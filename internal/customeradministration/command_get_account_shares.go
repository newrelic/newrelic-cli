package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getAccountSharesCursor                     string
	getAccountSharesAccountIdEq                int
	getAccountSharesLimitingDataAccessPolicyEq string
	getAccountSharesTargetIdEq                 string
	getAccountSharesSortDirection              string
	getAccountSharesSortKey                    string
)

var CmdGetAccountShares = &cobra.Command{
	Use:   "getAccountShares",
	Short: "Get account shares",
	Long:  "Retrieve a collection of account shares for the current organization.",
	Example: `newrelic customeradministration getAccountShares --accountIdEq 12345
newrelic customeradministration getAccountShares --accountIdEq 12345 --targetIdEq some-target-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationAccountShareFilterInput{
			AccountID: customeradministration.OrganizationAccountIdInput{
				Eq: getAccountSharesAccountIdEq,
			},
			LimitingDataAccessPolicyId: customeradministration.OrganizationLimitingDataAccessPolicyIdInput{
				Eq: getAccountSharesLimitingDataAccessPolicyEq,
			},
		}

		if cmd.Flags().Changed("targetIdEq") {
			filter.TargetId = &customeradministration.OrganizationTargetIdInput{
				Eq: getAccountSharesTargetIdEq,
			}
		}

		var sort []customeradministration.OrganizationAccountShareSortInput
		if cmd.Flags().Changed("sortDirection") || cmd.Flags().Changed("sortKey") {
			sort = []customeradministration.OrganizationAccountShareSortInput{
				{
					Direction: customeradministration.OrganizationAccountShareSortDirectionEnum(getAccountSharesSortDirection),
					Key:       customeradministration.OrganizationAccountShareSortKeyEnum(getAccountSharesSortKey),
				},
			}
		}

		result, err := client.NRClient.CustomerAdministration.GetAccountSharesWithContext(utils.SignalCtx, getAccountSharesCursor, filter, sort)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetAccountShares)

	CmdGetAccountShares.Flags().StringVar(&getAccountSharesCursor, "cursor", "", "Cursor for paginating results")
	CmdGetAccountShares.Flags().IntVar(&getAccountSharesAccountIdEq, "accountIdEq", 0, "Filter by account ID (exact match)")
	CmdGetAccountShares.Flags().StringVar(&getAccountSharesLimitingDataAccessPolicyEq, "limitingDataAccessPolicyIdEq", "", "Filter by limiting data access policy ID (exact match)")
	CmdGetAccountShares.Flags().StringVar(&getAccountSharesTargetIdEq, "targetIdEq", "", "Filter by target ID (exact match)")
	CmdGetAccountShares.Flags().StringVar(&getAccountSharesSortDirection, "sortDirection", "", "Sort direction for results")
	CmdGetAccountShares.Flags().StringVar(&getAccountSharesSortKey, "sortKey", "", "Sort key for results")

	utils.LogIfError(CmdGetAccountShares.MarkFlagRequired("accountIdEq"))
}
