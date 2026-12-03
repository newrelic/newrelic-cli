package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	createWeeklyDowntimeAccountID         int
	createWeeklyDowntimeEndRepeatOnDate   string
	createWeeklyDowntimeEndRepeatOnRepeat int
	createWeeklyDowntimeEndTime           string
	createWeeklyDowntimeMaintenanceDays   []string
	createWeeklyDowntimeMonitorGUIDs      []string
	createWeeklyDowntimeName              string
	createWeeklyDowntimeStartTime         string
	createWeeklyDowntimeTimezone          string
)

var CmdCreateWeeklyMonitorDowntime = &cobra.Command{
	Use:     "create-weekly-monitor-downtime",
	Short:   "Create a Synthetics monitor downtime that runs weekly",
	Long:    "Create a Synthetics monitor downtime that runs on a weekly schedule.",
	Example: `newrelic synthetics create-weekly-monitor-downtime --accountId 12345 --name "Weekly Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "America/New_York" --maintenanceDays MONDAY --maintenanceDays WEDNESDAY`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		endRepeat := synthetics.SyntheticsDateWindowEndConfig{
			OnDate:   synthetics.Date(createWeeklyDowntimeEndRepeatOnDate),
			OnRepeat: createWeeklyDowntimeEndRepeatOnRepeat,
		}

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range createWeeklyDowntimeMonitorGUIDs {
			monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
		}

		var maintenanceDays []synthetics.SyntheticsMonitorDowntimeWeekDays
		for _, d := range createWeeklyDowntimeMaintenanceDays {
			maintenanceDays = append(maintenanceDays, synthetics.SyntheticsMonitorDowntimeWeekDays(d))
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateWeeklyMonitorDowntimeWithContext(
			utils.SignalCtx,
			createWeeklyDowntimeAccountID,
			endRepeat,
			synthetics.NaiveDateTime(createWeeklyDowntimeEndTime),
			maintenanceDays,
			monitorGUIDs,
			createWeeklyDowntimeName,
			synthetics.NaiveDateTime(createWeeklyDowntimeStartTime),
			createWeeklyDowntimeTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateWeeklyMonitorDowntime)

	CmdCreateWeeklyMonitorDowntime.Flags().IntVar(&createWeeklyDowntimeAccountID, "accountId", 0, "The account ID associated with the monitor downtime")
	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&createWeeklyDowntimeEndRepeatOnDate, "endRepeatOnDate", "", "End the monitor downtime on a particular date (ISO8601 date string)")
	CmdCreateWeeklyMonitorDowntime.Flags().IntVar(&createWeeklyDowntimeEndRepeatOnRepeat, "endRepeatOnRepeat", 0, "End the monitor downtime after a set number of occurrences")
	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&createWeeklyDowntimeEndTime, "endTime", "", "The date and time in which the monitor downtime will end (NaiveDateTime string)")
	CmdCreateWeeklyMonitorDowntime.Flags().StringSliceVar(&createWeeklyDowntimeMaintenanceDays, "maintenanceDays", []string{}, "Days of the week the monitor downtime will run (e.g. MONDAY, TUESDAY)")
	CmdCreateWeeklyMonitorDowntime.Flags().StringSliceVar(&createWeeklyDowntimeMonitorGUIDs, "monitorGuids", []string{}, "The monitor GUIDs associated with the monitor downtime")
	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&createWeeklyDowntimeName, "name", "", "The name of the monitor downtime")
	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&createWeeklyDowntimeStartTime, "startTime", "", "The date and time in which the monitor downtime will begin (NaiveDateTime string)")
	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&createWeeklyDowntimeTimezone, "timezone", "", "The timezone the time values will be in")

	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("endTime"))
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("maintenanceDays"))
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("timezone"))
}
