package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	// Fleet update flags
	updateFleetID          string
	updateFleetName        string
	updateFleetDescription string

	// Fleet deployment update flags
	updateDeploymentID          string
	updateDeploymentName        string
	updateDeploymentDescription string
)

// CmdFleetUpdate updates an existing fleet entity
var CmdFleetUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing fleet entity",
	Long:    "Update an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet update --id <fleetId> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlUpdateFleetEntityInput{
			Name:        updateFleetName,
			Description: updateFleetDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetWithContext(utils.SignalCtx, input, updateFleetID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

// CmdFleetDeploymentUpdate updates an existing fleet deployment
var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing fleet deployment",
	Long:    "Update an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment update --id <deploymentId> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentUpdateInput{
			Name:        updateDeploymentName,
			Description: updateDeploymentDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetDeploymentWithContext(utils.SignalCtx, input, updateDeploymentID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	// Register fleet update under cmdFleet
	cmdFleet.AddCommand(CmdFleetUpdate)

	CmdFleetUpdate.Flags().StringVar(&updateFleetID, "id", "", "Fleet entity ID to update")
	CmdFleetUpdate.Flags().StringVar(&updateFleetName, "name", "", "New name for the fleet")
	CmdFleetUpdate.Flags().StringVar(&updateFleetDescription, "description", "", "New description for the fleet")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))

	// Register deployment update under cmdDeployment
	cmdDeployment.AddCommand(CmdFleetDeploymentUpdate)

	CmdFleetDeploymentUpdate.Flags().StringVar(&updateDeploymentID, "id", "", "Fleet deployment entity ID to update")
	CmdFleetDeploymentUpdate.Flags().StringVar(&updateDeploymentName, "name", "", "New name for the fleet deployment")
	CmdFleetDeploymentUpdate.Flags().StringVar(&updateDeploymentDescription, "description", "", "New description for the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("id"))
}
