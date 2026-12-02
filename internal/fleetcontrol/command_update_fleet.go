package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var CmdFleetUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing fleet entity",
	Long:    "Update an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet update --id <fleetId> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlUpdateFleetEntityInput{
			Name:        fleetUpdateName,
			Description: fleetUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetWithContext(utils.SignalCtx, input, fleetUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

var (
	fleetUpdateID          string
	fleetUpdateName        string
	fleetUpdateDescription string
)

func init() {
	Command.AddCommand(CmdFleetUpdate)
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateID, "id", "", "The ID of the fleet entity to update")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateName, "name", "", "The new name of the fleet entity")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateDescription, "description", "", "The new description of the fleet entity")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))
}
