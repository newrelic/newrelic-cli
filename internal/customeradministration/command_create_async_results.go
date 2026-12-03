package customeradministration

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/customeradministration"
)

var (
	getOrganizationCreateAsyncResultsCursor      string
	getOrganizationCreateAsyncResultsJobIdEq     string
	getOrganizationCreateAsyncResultsCustomerIdEq string
)

var CmdGetOrganizationCreateAsyncResults = &cobra.Command{
	Use:   "getOrganizationCreateAsyncResults",
	Short: "Get organization create async results",
	Long:  "Retrieve a collection of organization create async results filtered by the provided inputs.",
	Example: `newrelic customeradministration getOrganizationCreateAsyncResults
newrelic customeradministration getOrganizationCreateAsyncResults --jobIdEq some-job-id`,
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
				Eq: getOrganizationCreateAsyncResultsCustomerIdEq,
			}
		}

		result, err := client.NRClient.CustomerAdministration.GetOrganizationCreateAsyncResultsWithContext(utils.SignalCtx, getOrganizationCreateAsyncResultsCursor, filter)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetOrganizationCreateAsyncResults)

	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsCursor, "cursor", "", "Cursor for paginating through organization create async results")
	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsJobIdEq, "jobIdEq", "", "Filter organization create async results by job ID (exact match)")
	CmdGetOrganizationCreateAsyncResults.Flags().StringVar(&getOrganizationCreateAsyncResultsCustomerIdEq, "customerIdEq", "", "Filter organization create async results by customer ID (exact match)")
}
