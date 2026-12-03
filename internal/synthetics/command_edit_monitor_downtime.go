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

	// daily config
	editDailyEndTime   string
	editDailyStartTime string
	editDailyTimezone  string
	editDailyOnDate    string
	editDailyOnRepeat  int

	// once config
	editOnceEndTime   string
	editOnceStartTime string
	editOnceTimezone  string

	// weekly config
	editWeeklyEndTime         string
	editWeeklyStartTime       string
	editWeeklyTimezone        string
	editWeeklyOnDate          string
	editWeeklyOnRepeat        int
	editWeeklyMaintenanceDays []string

	// monthly config
	editMonthlyEndTime   string
	editMonthlyStartTime string
	editMonthlyTimezone  string
	editMonthlyOnDate    string
	editMonthlyOnRepeat  int
)

var CmdEditMonitorDowntime = &cobra.Command{
	Use:   "edit-monitor-downtime",
	Short: "Edit a New Relic Synthetics monitor downtime",
	Long:  "Edit an existing New Relic Synthetics monitor downtime by specifying its GUID and the desired configuration.",
	Example: `newrelic synthetics edit-monitor-downtime --guid <downtimeGUID> --name "My Downtime" --once --onceStartTime "2024-01-01T00:00:00" --onceEndTime "2024-01-01T01:00:00" --onceTimezone "America/New_York"
newrelic synthetics edit-monitor-downtime --guid <downtimeGUID> --name "Daily Downtime" --daily --dailyStartTime "2024-01-01T00:00:00" --dailyEndTime "2024-01-01T01:00:00" --dailyTimezone "UTC"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		gUID := synthetics.EntityGUID(editDowntimeGUID)

		monGUIDs := make([]synthetics.EntityGUID, len(editDowntimeMonitorGUIDs))
		for i, g := range editDowntimeMonitorGUIDs {
			monGUIDs[i] = synthetics.EntityGUID(g)
		}

		daily := synthetics.SyntheticsMonitorDowntimeDailyConfig{
			EndTime:   synthetics.NaiveDateTime(editDailyEndTime),
			StartTime: synthetics.NaiveDateTime(editDailyStartTime),
			Timezone:  editDailyTimezone,
			EndRepeat: synthetics.SyntheticsDateWindowEndConfig{
				OnDate:   synthetics.Date(editDailyOnDate),
				OnRepeat: editDailyOnRepeat,
			},
		}

		once := synthetics.SyntheticsMonitorDowntimeOnceConfig{
			EndTime:   synthetics.NaiveDateTime(editOnceEndTime),
			StartTime: synthetics.NaiveDateTime(editOnceStartTime),
			Timezone:  editOnceTimezone,
		}

		weeklyMaintDays := make([]synthetics.SyntheticsMonitorDowntimeWeekDays, len(editWeeklyMaintenanceDays))
		for i, d := range editWeeklyMaintenanceDays {
			weeklyMaintDays[i] = synthetics.SyntheticsMonitorDowntimeWeekDays(d)
		}

		weekly := synthetics.SyntheticsMonitorDowntimeWeeklyConfig{
			EndTime:         synthetics.NaiveDateTime(editWeeklyEndTime),
			StartTime:       synthetics.NaiveDateTime(editWeeklyStartTime),
			Timezone:        editWeeklyTimezone,
			MaintenanceDays: weeklyMaintDays,
			EndRepeat: synthetics.SyntheticsDateWindowEndConfig{
				OnDate:   synthetics.Date(editWeeklyOnDate),
				OnRepeat: editWeeklyOnRepeat,
			},
		}

		monthly := synthetics.SyntheticsMonitorDowntimeMonthlyConfig{
			EndTime:   synthetics.NaiveDateTime(editMonthlyEndTime),
			StartTime: synthetics.NaiveDateTime(editMonthlyStartTime),
			Timezone:  editMonthlyTimezone,
			EndRepeat: synthetics.SyntheticsDateWindowEndConfig{
				OnDate:   synthetics.Date(editMonthlyOnDate),
				OnRepeat: editMonthlyOnRepeat,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsEditMonitorDowntimeWithContext(
			utils.SignalCtx,
			daily,
			gUID,
			monGUIDs,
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
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyEndTime, "dailyEndTime", "", "End time for daily downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyStartTime, "dailyStartTime", "", "Start time for daily downtime (NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyTimezone, "dailyTimezone", "", "Timezone for daily downtime (e.g. America/New_York)")
	CmdEditMonitorDowntime.Flags().StringVar(&editDailyOnDate, "dailyOnDate", "", "End the daily downtime on a particular date (Date, e.g. 2024-12-31)")
	CmdEditMonitorDowntime.Flags().IntVar(&editDailyOnRepeat, "dailyOnRepeat", 0, "End the daily downtime after a set number of occurrences")

	// once config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceEndTime, "onceEndTime", "", "End time for one-time downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceStartTime, "onceStartTime", "", "Start time for one-time downtime (NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editOnceTimezone, "onceTimezone", "", "Timezone for one-time downtime (e.g. America/New_York)")

	// weekly config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyEndTime, "weeklyEndTime", "", "End time for weekly downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyStartTime, "weeklyStartTime", "", "Start time for weekly downtime (NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyTimezone, "weeklyTimezone", "", "Timezone for weekly downtime (e.g. America/New_York)")
	CmdEditMonitorDowntime.Flags().StringVar(&editWeeklyOnDate, "weeklyOnDate", "", "End the weekly downtime on a particular date (Date, e.g. 2024-12-31)")
	CmdEditMonitorDowntime.Flags().IntVar(&editWeeklyOnRepeat, "weeklyOnRepeat", 0, "End the weekly downtime after a set number of occurrences")
	CmdEditMonitorDowntime.Flags().StringSliceVar(&editWeeklyMaintenanceDays, "weeklyMaintenanceDays", []string{}, "Days of the week for weekly downtime (e.g. MONDAY,TUESDAY)")

	// monthly config flags
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyEndTime, "monthlyEndTime", "", "End time for monthly downtime (NaiveDateTime, e.g. 2024-01-01T01:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyStartTime, "monthlyStartTime", "", "Start time for monthly downtime (NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyTimezone, "monthlyTimezone", "", "Timezone for monthly downtime (e.g. America/New_York)")
	CmdEditMonitorDowntime.Flags().StringVar(&editMonthlyOnDate, "monthlyOnDate", "", "End the monthly downtime on a particular date (Date, e.g. 2024-12-31)")
	CmdEditMonitorDowntime.Flags().IntVar(&editMonthlyOnRepeat, "monthlyOnRepeat", 0, "End the monthly downtime after a set number of occurrences")
}
