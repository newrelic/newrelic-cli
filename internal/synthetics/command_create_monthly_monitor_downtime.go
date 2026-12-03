package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	createMonthlyDowntimeAccountID         int
	createMonthlyDowntimeEndRepeatOnDate   string
	createMonthlyDowntimeEndRepeatOnRepeat int
	createMonthlyDowntimeEndTime           string
	createMonthlyDowntimeMonitorGUIDs      []string
	createMonthlyDowntimeName              string
	createMonthlyDowntimeStartTime         string
	createMonthlyDowntimeTimezone          string
	createMonthlyDowntimeDaysOfMonth       []int
)

var CmdCreateMonthlyMonitorDowntime = &cobra.Command{
	Use:     "create-monthly-monitor-downtime",
	Short:   "Create a Synthetics monitor downtime that runs monthly",
	Long:    "Create a Synthetics monitor downtime that runs monthly on specified days of the month.",
	Example: `newrelic synthetics create-monthly-monitor-downtime --accountId 12345 --name "Monthly Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "America/New_York" --daysOfMonth 1 --daysOfMonth 15`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		endRepeat := synthetics.SyntheticsDateWindowEndConfig{
			OnRepeat: createMonthlyDowntimeEndRepeatOnRepeat,
		}
		if createMonthlyDowntimeEndRepeatOnDate != "" {
			endRepeat.OnDate = synthetics.Date(createMonthlyDowntimeEndRepeatOnDate)
		}

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range createMonthlyDowntimeMonitorGUIDs {
			monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
		}

		frequency := synthetics.SyntheticsMonitorDowntimeMonthlyFrequency{
			DaysOfMonth: createMonthlyDowntimeDaysOfMonth,
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateMonthlyMonitorDowntimeWithContext(
			utils.SignalCtx,
			createMonthlyDowntimeAccountID,
			endRepeat,
			synthetics.NaiveDateTime(createMonthlyDowntimeEndTime),
			frequency,
			monitorGUIDs,
			createMonthlyDowntimeName,
			synthetics.NaiveDateTime(createMonthlyDowntimeStartTime),
			createMonthlyDowntimeTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateMonthlyMonitorDowntime)

	CmdCreateMonthlyMonitorDowntime.Flags().IntVar(&createMonthlyDowntimeAccountID, "accountId", 0, "The account ID associated with the monitor downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&createMonthlyDowntimeEndRepeatOnDate, "endRepeatOnDate", "", "End the monitor downtime on a particular date (ISO8601 date string)")
	CmdCreateMonthlyMonitorDowntime.Flags().IntVar(&createMonthlyDowntimeEndRepeatOnRepeat, "endRepeatOnRepeat", 0, "End the monitor downtime after a set number of occurrences")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&createMonthlyDowntimeEndTime, "endTime", "", "The date and time at which the monitor downtime ends (NaiveDateTime ISO8601 string)")
	CmdCreateMonthlyMonitorDowntime.Flags().StringSliceVar(&createMonthlyDowntimeMonitorGUIDs, "monitorGuids", []string{}, "The monitor GUIDs to associate with the monitor downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&createMonthlyDowntimeName, "name", "", "The name of the monitor downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&createMonthlyDowntimeStartTime, "startTime", "", "The date and time at which the monitor downtime begins (NaiveDateTime ISO8601 string)")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&createMonthlyDowntimeTimezone, "timezone", "", "The timezone for the monitor downtime time values")
	CmdCreateMonthlyMonitorDowntime.Flags().IntSliceVar(&createMonthlyDowntimeDaysOfMonth, "daysOfMonth", []int{}, "The days of the month on which the monitor downtime runs")

	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("endTime"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("timezone"))
}
