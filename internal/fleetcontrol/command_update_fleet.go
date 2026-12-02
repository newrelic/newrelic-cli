package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	fleetUpdateID          string
	fleetUpdateName        string
	fleetUpdateDescription string
)

// CmdFleetUpdate updates an existing fleet entity
var CmdFleetUpdate = &cobra.Command{
	Use:     "update-fleet",
	Short:   "Update an existing fleet entity",
	Long:    "Update the details of an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol update-fleet --id <fleet-id> --name new-name",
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

func init() {
	Command.AddCommand(CmdFleetUpdate)
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateID, "id", "", "The fleet entity ID")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateName, "name", "", "The fleet entity name")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateDescription, "description", "", "The fleet entity description")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))
}
