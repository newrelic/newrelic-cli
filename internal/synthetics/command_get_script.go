package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	getScriptAccountID   int
	getScriptMonitorGUID string
)

var CmdGetScript = &cobra.Command{
	Use:     "getScript",
	Short:   "Get the script for a New Relic Synthetics scripted monitor",
	Long:    "Get the script for a New Relic Synthetics scripted monitor by account ID and monitor GUID.",
	Example: "newrelic synthetics getScript --accountId 12345 --monitorGuid <monitorGUID>",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.GetScriptWithContext(
			utils.SignalCtx,
			getScriptAccountID,
			synthetics.EntityGUID(getScriptMonitorGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetScript)
	CmdGetScript.Flags().IntVar(&getScriptAccountID, "accountId", 0, "The account ID associated with the Synthetics monitor")
	CmdGetScript.Flags().StringVar(&getScriptMonitorGUID, "monitorGuid", "", "The GUID of the Synthetics scripted monitor")
	utils.LogIfError(CmdGetScript.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdGetScript.MarkFlagRequired("monitorGuid"))
}
