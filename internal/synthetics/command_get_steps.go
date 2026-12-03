package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	getStepsAccountID   int
	getStepsMonitorGUID string
)

var CmdGetSteps = &cobra.Command{
	Use:     "steps",
	Short:   "Get the steps for a New Relic Synthetics step monitor",
	Long:    "Get the steps used by the specified New Relic Synthetics step monitor.",
	Example: `newrelic synthetics steps --accountId 12345 --monitorGuid <monitorGUID>`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.GetStepsWithContext(
			utils.SignalCtx,
			getStepsAccountID,
			synthetics.EntityGUID(getStepsMonitorGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetSteps)
	CmdGetSteps.Flags().IntVar(&getStepsAccountID, "accountId", 0, "The account ID of the monitor")
	CmdGetSteps.Flags().StringVar(&getStepsMonitorGUID, "monitorGuid", "", "The GUID of the step monitor")
	utils.LogIfError(CmdGetSteps.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdGetSteps.MarkFlagRequired("monitorGuid"))
}
