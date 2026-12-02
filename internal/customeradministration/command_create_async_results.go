package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getOrganizationCreateAsyncResultsCursor    string
	getOrganizationCreateAsyncResultsJobIdEq   string
	getOrganizationCreateAsyncResultsCustomerEq string
)

var CmdGetOrganizationCreateAsyncResults = &cobra.Command{
	Use:   "getOrganizationCreateAsyncResults",
	Short: "Get organization create async results",
	Long:  "Retrieve async results for organization creation operations, with optional filtering and pagination.",
	Example: `newrelic customeradministration getOrganizationCreateAsyncResults
newrelic customeradministration getOrganizationCreateAsyncResults --cursor some-cursor --jobIdEq some-job-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filter := customeradministration.OrganizationOrganizationCreateAsyncResultFilterInput{}

		if cmd.Flags().Changed("jobIdEq") {
			filter.JobId = &customeradministration.OrganizationOrganizationCreateJobIdInput{
				Eq: getOrganizationCreateAsyncResultsJobIdEq,
			}
		}

		if cmd.Flags().Changed("customerIdEq") {
			filter.CustomerId = &customeradministration.OrganizationOrganizationCreateJobCustomerIdInput{
				Eq: getOrganizationCreateAsyncResultsCustomerEq,
			}
		}

		result, err := client.NRClient.CustomerAdministration.GetOrganizationCreateAsyncResultsWithContext(utils.SignalCtx, getOrganizationCreateAsyncResultsCursor, filter)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetOrganizationCreateAsyncResults)

	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsCursor, "cursor", "", "Cursor for pagination")
	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsJobIdEq, "jobIdEq", "", "Filter by organization create job ID (exact match)")
	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsCustomerEq, "customerIdEq", "", "Filter by customer ID (exact match)")
}
