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
	createAffectedEntities   []string
	createAffectedEntityType string
	createDescription        string
	createDuration           int64
	createName               string
	createRrule              string
	createScopeID            string
	createScopeType          string
	createStartTime          string
	createTimezone           string
)

var CmdMaintenanceWindowCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new maintenance window",
	Long:    "Create a new maintenance window configuration in New Relic.",
	Example: `newrelic maintenancewindow create --name "My Window" --affectedEntityType ACCOUNT --duration 60 --startTime "2024-01-01T00:00:00" --timezone "UTC"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := maintenancewindow.MaintenanceWindowConfigCreateInput{
			AffectedEntities:   createAffectedEntities,
			AffectedEntityType: maintenancewindow.MaintenanceWindowAffectedEntityType(createAffectedEntityType),
			Duration:           workloads.Duration(fmt.Sprintf("%d", createDuration)),
			Name:               createName,
			StartTime:          maintenancewindow.NaiveDateTime(createStartTime),
			Timezone:           createTimezone,
		}

		if cmd.Flags().Changed("description") {
			input.Description = &createDescription
		}

		if cmd.Flags().Changed("rrule") {
			input.Rrule = &createRrule
		}

		if cmd.Flags().Changed("scopeId") || cmd.Flags().Changed("scopeType") {
			input.Scope = maintenancewindow.MaintenanceWindowScopedReferenceInput{
				ID:   createScopeID,
				Type: maintenancewindow.MaintenanceWindowEntityScope(createScopeType),
			}
		}

		result, err := client.NRClient.MaintenanceWindow.MaintenanceWindowCreateWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowCreate)

	CmdMaintenanceWindowCreate.Flags().StringSliceVar(&createAffectedEntities, "affectedEntities", []string{}, "List of affected entity GUIDs")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createAffectedEntityType, "affectedEntityType", "", "Type of affected entities (e.g. ACCOUNT)")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createDescription, "description", "", "Description of the maintenance window")
	CmdMaintenanceWindowCreate.Flags().Int64Var(&createDuration, "duration", 0, "Duration of the maintenance window in minutes")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createName, "name", "", "Name of the maintenance window")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createRrule, "rrule", "", "Recurrence rule (RRULE) for the maintenance window")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createScopeID, "scopeId", "", "ID of the scope reference")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createScopeType, "scopeType", "", "Type of the scope reference")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createStartTime, "startTime", "", "Start time of the maintenance window (e.g. 2024-01-01T00:00:00)")
	CmdMaintenanceWindowCreate.Flags().StringVar(&createTimezone, "timezone", "", "Timezone for the maintenance window (e.g. UTC)")

	utils.LogIfError(CmdMaintenanceWindowCreate.MarkFlagRequired("affectedEntityType"))
	utils.LogIfError(CmdMaintenanceWindowCreate.MarkFlagRequired("duration"))
	utils.LogIfError(CmdMaintenanceWindowCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdMaintenanceWindowCreate.MarkFlagRequired("startTime"))
	utils.LogIfError(CmdMaintenanceWindowCreate.MarkFlagRequired("timezone"))
}
