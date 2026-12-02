package maintenancewindow

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/maintenancewindow"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workloads"
)

var (
	updateID               string
	updateAffectedEntities []string
	updateDescription      string
	updateDuration         int64
	updateName             string
	updateRrule            string
	updateStartTime        string
	updateTimezone         string
)

var CmdMaintenanceWindowUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing maintenance window",
	Long:    "Update an existing maintenance window configuration in New Relic.",
	Example: `newrelic maintenancewindow update --id "abc123" --name "Updated Window" --duration 120 --startTime "2024-06-01T00:00:00" --timezone "UTC"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := maintenancewindow.MaintenanceWindowConfigUpdateInput{}

		if cmd.Flags().Changed("affectedEntities") {
			input.AffectedEntities = updateAffectedEntities
		}

		if cmd.Flags().Changed("description") {
			input.Description = &updateDescription
		}

		if cmd.Flags().Changed("duration") {
			input.Duration = workloads.Duration(fmt.Sprintf("%d", updateDuration))
		}

		if cmd.Flags().Changed("name") {
			input.Name = updateName
		}

		if cmd.Flags().Changed("rrule") {
			input.Rrule = &updateRrule
		}

		if cmd.Flags().Changed("startTime") {
			input.StartTime = maintenancewindow.NaiveDateTime(updateStartTime)
		}

		if cmd.Flags().Changed("timezone") {
			input.Timezone = updateTimezone
		}

		result, err := client.NRClient.MaintenanceWindow.MaintenanceWindowUpdateWithContext(utils.SignalCtx, updateID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowUpdate)

	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateID, "id", "", "ID of the maintenance window to update")
	CmdMaintenanceWindowUpdate.Flags().StringSliceVar(&updateAffectedEntities, "affectedEntities", []string{}, "List of affected entity GUIDs")
	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateDescription, "description", "", "Description of the maintenance window")
	CmdMaintenanceWindowUpdate.Flags().Int64Var(&updateDuration, "duration", 0, "Duration of the maintenance window in minutes")
	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateName, "name", "", "Name of the maintenance window")
	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateRrule, "rrule", "", "Recurrence rule (RRULE) for the maintenance window")
	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateStartTime, "startTime", "", "Start time of the maintenance window (e.g. 2024-01-01T00:00:00)")
	CmdMaintenanceWindowUpdate.Flags().StringVar(&updateTimezone, "timezone", "", "Timezone for the maintenance window (e.g. UTC)")

	utils.LogIfError(CmdMaintenanceWindowUpdate.MarkFlagRequired("id"))
}
