package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAsyncJobId string
)

var CmdOrganizationGetCreateAsyncResults = &cobra.Command{
	Use:     "get-create-async-results",
	Short:   "Get async results of an organization create job",
	Long:    "Get the async results of a New Relic organization create job by job ID.",
	Example: `newrelic organization get-create-async-results --jobId abc123`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Organization.GetOrganization()
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationGetCreateAsyncResults)
	CmdOrganizationGetCreateAsyncResults.Flags().StringVar(&getAsyncJobId, "jobId", "", "The job ID of the organization create async operation")
	utils.LogIfError(CmdOrganizationGetCreateAsyncResults.MarkFlagRequired("jobId"))
}
