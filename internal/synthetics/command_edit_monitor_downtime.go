package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	editDowntimeGUID         string
	editDowntimeMonitorGUIDs []string
	editDowntimeName         string

	// daily config flags
	editDailyEndTime   string
	editDailyStartTime string
	editDailyTimezone  string

	// once config flags
	editOnceEndTime   string
	editOnceStartTime string
	editOnceTimezone  string

	// weekly config flags
	editWeeklyEndTime         string
	editWeeklyStartTime       string
	editWeeklyTimezone        string
	editWeeklyMaintenanceDays []string

	// monthly config flags
	editMonthlyEndTime   string
	editMonthlyStartTime string
	editMonthlyTimezone  string
)

var CmdEditMonitorDowntime = &cobra.Command{
	Use:   "edit-monitor-downtime",
	Short: "Edit a Synthetics monitor downtime",
	Long:  "Edit an existing Synthetics monitor downtime by providing updated configuration for the downtime type (once, daily, weekly, or monthly).",
	Example: `newrelic synthetics edit-monitor-downtime --guid <downtimeGUID> --name "My Downtime" --onceEndTime "2024-01-01T02:00:00" --onceStartTime "2024-01-01T01:00:00" --onceTimezone "America/New_York"
newrelic synthetics edit-monitor-downtime --guid <downtimeGUID> --name "Daily Downtime" --dailyEndTime "02:00:00" --dailyStartTime "01:00:00" --dailyTimezone "UTC"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		gUID := synthetics.EntityGUID(editDowntimeGUID)

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range editDowntimeMonitorGUIDs {
			monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
		}

		daily := synthetics.SyntheticsMonitorDowntimeDailyConfig{
			EndTime:   synthetics.NaiveDateTime(editDailyEndTime),
			StartTime: synthetics.NaiveDateTime(editDailyStartTime),
			Timezone:  editDailyTimezone,
		}

		once := synthetics.SyntheticsMonitorDowntimeOnceConfig{
			EndTime:   synthetics.NaiveDateTime(editOnceEndTime),
			StartTime: synthetics.NaiveDateTime(editOnceStartTime),
			Timezone:  editOnceTimezone,
		}

		var weeklyMaintDays []synthetics.SyntheticsMonitorDowntimeWeekDays
		for _, d := range editWeeklyMaintenanceDays {
			weeklyMaintDays = append(weeklyMaintDays, synthetics.SyntheticsMonitorDowntimeWeekDays(d))
		}

		weekly := synthetics.SyntheticsMonitorDowntimeWeeklyConfig{
			EndTime:         synthetics.NaiveDateTime(editWeeklyEndTime),
			StartTime:       synthetics.NaiveDateTime(editWeeklyStartTime),
			Timezone:        editWeeklyTimezone,
			MaintenanceDays: weeklyMaintDays,
		}

		monthly := synthetics.SyntheticsMonitorDowntimeMonthlyConfig{
			EndTime:   synthetics.NaiveDateTime(editMonthlyEndTime),
			StartTime: synthetics.NaiveDateTime(editMonthlyStartTime),
			Timezone:  editMonthlyTimezone,
		}

		result, err := client.NRClient.Synthetics.SyntheticsEditMonitorDowntimeWithContext(
			utils.SignalCtx,
			daily,
			gUID,
			monitorGUIDs,
			monthly,
			editDowntimeName,
			once,
			weekly,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdEditMonitorDowntime)

	CmdEditMonitorDowntime.Flags().StringVar(&editDowntimeGUID, "guid", "", "The GUID of the monitor downtime to edit")
	utils.LogIfError(CmdEditMonitorDowntime.MarkFlagRequired("guid"))

	CmdEditMonitorDowntime.Flags().StringVar(&editDowntimeName, "name", "", "The name of the monitor downtime")
	CmdEditMonitorDowntime.Flags().StringSliceVar(&editDowntimeMonitorGUIDs, "monitorGuids", []string{}, "Comma-separated list of monitor GUIDs associated with the downtime")

	// daily config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyEndTime, "dailyEndTime", "", "End time for daily downtime (NaiveDateTime, e.g. 2024-01-01T02:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyStartTime, "dailyStartTime", "", "Start time for daily downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyTimezone, "dailyTimezone", "", "Timezone for daily downtime (e.g. America/New_York)")

	// once config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceEndTime, "onceEndTime", "", "End time for one-time downtime (NaiveDateTime, e.g. 2024-01-01T02:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceStartTime, "onceStartTime", "", "Start time for one-time downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceTimezone, "onceTimezone", "", "Timezone for one-time downtime (e.g. America/New_York)")

	// weekly config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyEndTime, "weeklyEndTime", "", "End time for weekly downtime (NaiveDateTime, e.g. 2024-01-01T02:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyStartTime, "weeklyStartTime", "", "Start time for weekly downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyTimezone, "weeklyTimezone", "", "Timezone for weekly downtime (e.g. America/New_York)")
	CmdEditMonitorDowntime.Flags().StringSliceVar(&editWeeklyMaintenanceDays, "weeklyMaintenanceDays", []string{}, "Comma-separated list of maintenance days for weekly downtime (e.g. MONDAY,TUESDAY)")

	// monthly config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyEndTime, "monthlyEndTime", "", "End time for monthly downtime (NaiveDateTime, e.g. 2024-01-01T02:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyStartTime, "monthlyStartTime", "", "Start time for monthly downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyTimezone, "monthlyTimezone", "", "Timezone for monthly downtime (e.g. America/New_York)")
}
