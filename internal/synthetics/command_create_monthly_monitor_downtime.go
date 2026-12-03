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
	cmdCreateMonthlyDowntimeAccountID         int
	cmdCreateMonthlyDowntimeEndRepeatOnDate   string
	cmdCreateMonthlyDowntimeEndRepeatOnRepeat int
	cmdCreateMonthlyDowntimeEndTime           string
	cmdCreateMonthlyDowntimeFreqDaysOfMonth   []int
	cmdCreateMonthlyDowntimeMonitorGUIDs      []string
	cmdCreateMonthlyDowntimeName              string
	cmdCreateMonthlyDowntimeStartTime         string
	cmdCreateMonthlyDowntimeTimezone          string
)

var CmdCreateMonthlyMonitorDowntime = &cobra.Command{
	Use:     "create-monthly-monitor-downtime",
	Short:   "Create a monitor downtime that runs monthly",
	Long:    "Create a Synthetics monitor downtime that runs on a monthly schedule.",
	Example: `newrelic synthetics create-monthly-monitor-downtime --name "Monthly Downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T01:00:00" --timezone "America/New_York" --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := cmdCreateMonthlyDowntimeAccountID
		if accountID == 0 {
			accountID = configAPI.GetActiveProfileAccountID()
		}

		endRepeat := synthetics.SyntheticsDateWindowEndConfig{
			OnDate:   synthetics.Date(cmdCreateMonthlyDowntimeEndRepeatOnDate),
			OnRepeat: cmdCreateMonthlyDowntimeEndRepeatOnRepeat,
		}

		frequency := synthetics.SyntheticsMonitorDowntimeMonthlyFrequency{
			DaysOfMonth: cmdCreateMonthlyDowntimeFreqDaysOfMonth,
		}

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range cmdCreateMonthlyDowntimeMonitorGUIDs {
			monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateMonthlyMonitorDowntimeWithContext(
			utils.SignalCtx,
			accountID,
			endRepeat,
			synthetics.NaiveDateTime(cmdCreateMonthlyDowntimeEndTime),
			frequency,
			monitorGUIDs,
			cmdCreateMonthlyDowntimeName,
			synthetics.NaiveDateTime(cmdCreateMonthlyDowntimeStartTime),
			cmdCreateMonthlyDowntimeTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateMonthlyMonitorDowntime)

	CmdCreateMonthlyMonitorDowntime.Flags().IntVar(&cmdCreateMonthlyDowntimeAccountID, "accountId", 0, "The account ID for the monitor downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&cmdCreateMonthlyDowntimeEndRepeatOnDate, "endRepeatOnDate", "", "End the monitor downtime on a particular date (ISO8601 date string)")
	CmdCreateMonthlyMonitorDowntime.Flags().IntVar(&cmdCreateMonthlyDowntimeEndRepeatOnRepeat, "endRepeatOnRepeat", 0, "End the monitor downtime after a set number of occurrences")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&cmdCreateMonthlyDowntimeEndTime, "endTime", "", "The date and time the monitor downtime ends (NaiveDateTime ISO8601 string)")
	CmdCreateMonthlyMonitorDowntime.Flags().IntSliceVar(&cmdCreateMonthlyDowntimeFreqDaysOfMonth, "frequencyDaysOfMonth", []int{}, "Days of the month the monitor downtime runs")
	CmdCreateMonthlyMonitorDowntime.Flags().StringSliceVar(&cmdCreateMonthlyDowntimeMonitorGUIDs, "monitorGuids", []string{}, "Monitor GUIDs to associate with the downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&cmdCreateMonthlyDowntimeName, "name", "", "The name of the monitor downtime")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&cmdCreateMonthlyDowntimeStartTime, "startTime", "", "The date and time the monitor downtime begins (NaiveDateTime ISO8601 string)")
	CmdCreateMonthlyMonitorDowntime.Flags().StringVar(&cmdCreateMonthlyDowntimeTimezone, "timezone", "", "The timezone for the monitor downtime time values")

	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("endTime"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdCreateMonthlyMonitorDowntime.MarkFlagRequired("timezone"))
}
