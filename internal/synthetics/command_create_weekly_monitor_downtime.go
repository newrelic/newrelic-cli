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
	cwmdEndRepeatOnDate   string
	cwmdEndRepeatOnRepeat int
	cwmdEndTime           string
	cwmdMaintenanceDays   []string
	cwmdMonitorGUIDs      []string
	cwmdName              string
	cwmdStartTime         string
	cwmdTimezone          string
)

var CmdCreateWeeklyMonitorDowntime = &cobra.Command{
	Use:     "create-weekly-monitor-downtime",
	Short:   "Create a Synthetics monitor downtime that runs weekly",
	Long:    "Create a Synthetics monitor downtime that runs weekly on the specified maintenance days.",
	Example: `newrelic synthetics create-weekly-monitor-downtime --name "Weekly downtime" --startTime "2024-01-01T00:00:00" --endTime "2024-01-01T02:00:00" --timezone "America/New_York" --maintenanceDays MONDAY --maintenanceDays WEDNESDAY`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		endRepeat := synthetics.SyntheticsDateWindowEndConfig{
			OnDate:   synthetics.Date(cwmdEndRepeatOnDate),
			OnRepeat: cwmdEndRepeatOnRepeat,
		}

		var maintenanceDays []synthetics.SyntheticsMonitorDowntimeWeekDays
		for _, d := range cwmdMaintenanceDays {
			maintenanceDays = append(maintenanceDays, synthetics.SyntheticsMonitorDowntimeWeekDays(d))
		}

		var monitorGUIDs []synthetics.EntityGUID
		for _, g := range cwmdMonitorGUIDs {
			monitorGUIDs = append(monitorGUIDs, synthetics.EntityGUID(g))
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateWeeklyMonitorDowntimeWithContext(
			utils.SignalCtx,
			accountID,
			endRepeat,
			synthetics.NaiveDateTime(cwmdEndTime),
			maintenanceDays,
			monitorGUIDs,
			cwmdName,
			synthetics.NaiveDateTime(cwmdStartTime),
			cwmdTimezone,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateWeeklyMonitorDowntime)

	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&cwmdName, "name", "", "Name of the monitor downtime")
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("name"))

	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&cwmdStartTime, "startTime", "", "Start time of the monitor downtime (ISO 8601 NaiveDateTime, e.g. 2024-01-01T00:00:00)")
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("startTime"))

	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&cwmdEndTime, "endTime", "", "End time of the monitor downtime (ISO 8601 NaiveDateTime, e.g. 2024-01-01T02:00:00)")
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("endTime"))

	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&cwmdTimezone, "timezone", "", "Timezone for the monitor downtime (e.g. America/New_York)")
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("timezone"))

	CmdCreateWeeklyMonitorDowntime.Flags().StringSliceVar(&cwmdMaintenanceDays, "maintenanceDays", []string{}, "Days of the week for the downtime (e.g. MONDAY, WEDNESDAY)")
	utils.LogIfError(CmdCreateWeeklyMonitorDowntime.MarkFlagRequired("maintenanceDays"))

	CmdCreateWeeklyMonitorDowntime.Flags().StringVar(&cwmdEndRepeatOnDate, "endRepeatOnDate", "", "End repeat on a specific date (ISO 8601 Date, e.g. 2024-12-31)")
	CmdCreateWeeklyMonitorDowntime.Flags().IntVar(&cwmdEndRepeatOnRepeat, "endRepeatOnRepeat", 0, "End repeat after a set number of occurrences")
	CmdCreateWeeklyMonitorDowntime.Flags().StringSliceVar(&cwmdMonitorGUIDs, "monitorGuids", []string{}, "GUIDs of monitors to associate with the downtime")
}
