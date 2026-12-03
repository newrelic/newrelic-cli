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
	dailyDowntimeName         string
	dailyDowntimeEndTime      string
	dailyDowntimeStartTime    string
	dailyDowntimeTimezone     string
	dailyDowntimeMonitorGUIDs []string
	dailyDowntimeOnDate       string
	dailyDowntimeOnRepeat     int
)

var CmdCreateDailyMonitorDowntime = &cobra.Command{
	Use:   "create-daily-monitor-downtime",
	Short: "Create a daily Synthetics monitor downtime",
	Long:  "Create a monitor downtime that runs on a daily schedule in New Relic Synthetics.",
	Example: `newrelic synthetics create-daily-monitor-downtime --name "Daily Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "America/New_York"
newrelic synthetics create-daily-monitor-downtime --name "Daily Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "UTC" --monitorGuids "guid1,guid2"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		endRepeat := synthetics.SyntheticsDateWindowEndConfig{}
		if dailyDowntimeOnDate != "" {
			endRepeat.OnDate = synthetics.Date(dailyDowntimeOnDate)
		}
		if dailyDowntimeOnRepeat != 0 {
			endRepeat.OnRepeat = dailyDowntimeOnRepeat
		}

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range dailyDowntimeMonitorGUIDs {
			if g != "" {
				monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateDailyMonitorDowntimeWithContext(
			utils.SignalCtx,
			accountID,
			endRepeat,
			synthetics.NaiveDateTime(dailyDowntimeEndTime),
			monitorGUIDs,
			dailyDowntimeName,
			synthetics.NaiveDateTime(dailyDowntimeStartTime),
			dailyDowntimeTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateDailyMonitorDowntime)

	CmdCreateDailyMonitorDowntime.Flags().StringVar(&dailyDowntimeName, "name", "", "Name of the monitor downtime")
	CmdCreateDailyMonitorDowntime.Flags().StringVar(&dailyDowntimeStartTime, "startTime", "", "Start time of the monitor downtime (ISO8601 NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdCreateDailyMonitorDowntime.Flags().StringVar(&dailyDowntimeEndTime, "endTime", "", "End time of the monitor downtime (ISO8601 NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdCreateDailyMonitorDowntime.Flags().StringVar(&dailyDowntimeTimezone, "timezone", "", "Timezone for the monitor downtime (e.g. America/New_York)")
	CmdCreateDailyMonitorDowntime.Flags().StringSliceVar(&dailyDowntimeMonitorGUIDs, "monitorGuids", []string{}, "Comma-separated list of monitor GUIDs to include in the downtime")
	CmdCreateDailyMonitorDowntime.Flags().StringVar(&dailyDowntimeOnDate, "onDate", "", "End the monitor downtime on a particular date (ISO8601 date, e.g. 2024-12-31)")
	CmdCreateDailyMonitorDowntime.Flags().IntVar(&dailyDowntimeOnRepeat, "onRepeat", 0, "End the monitor downtime after a set number of occurrences")

	utils.LogIfError(CmdCreateDailyMonitorDowntime.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateDailyMonitorDowntime.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdCreateDailyMonitorDowntime.MarkFlagRequired("endTime"))
	utils.LogIfError(CmdCreateDailyMonitorDowntime.MarkFlagRequired("timezone"))
}
