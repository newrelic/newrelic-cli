package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	onceEndTime      string
	onceStartTime    string
	onceTimezone     string
	onceName         string
	onceMonitorGUIDs []string
)

var CmdCreateOnceMonitorDowntime = &cobra.Command{
	Use:     "create-once-monitor-downtime",
	Short:   "Create a Synthetics monitor downtime that runs once",
	Long:    "Create a Synthetics monitor downtime that runs once at the specified start and end time.",
	Example: `newrelic synthetics create-once-monitor-downtime --name "My Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "America/New_York"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		var monitorEntityGUIDs []synthetics.EntityGUID
		for _, g := range onceMonitorGUIDs {
			monitorEntityGUIDs = append(monitorEntityGUIDs, synthetics.EntityGUID(g))
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateOnceMonitorDowntimeWithContext(
			utils.SignalCtx,
			accountID,
			synthetics.NaiveDateTime(onceEndTime),
			monitorEntityGUIDs,
			onceName,
			synthetics.NaiveDateTime(onceStartTime),
			onceTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateOnceMonitorDowntime)

	CmdCreateOnceMonitorDowntime.Flags().StringVar(&onceName, "name", "", "Name of the monitor downtime")
	CmdCreateOnceMonitorDowntime.Flags().StringVar(&onceStartTime, "startTime", "", "Start time of the monitor downtime (ISO8601 NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdCreateOnceMonitorDowntime.Flags().StringVar(&onceEndTime, "endTime", "", "End time of the monitor downtime (ISO8601 NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdCreateOnceMonitorDowntime.Flags().StringVar(&onceTimezone, "timezone", "", "Timezone for the monitor downtime (e.g. America/New_York)")
	CmdCreateOnceMonitorDowntime.Flags().StringSliceVar(&onceMonitorGUIDs, "monitorGuids", []string{}, "List of monitor GUIDs to include in the downtime")

	utils.LogIfError(CmdCreateOnceMonitorDowntime.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateOnceMonitorDowntime.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdCreateOnceMonitorDowntime.MarkFlagRequired("endTime"))
	utils.LogIfError(CmdCreateOnceMonitorDowntime.MarkFlagRequired("timezone"))
}
