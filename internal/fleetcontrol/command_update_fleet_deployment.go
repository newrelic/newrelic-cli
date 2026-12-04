package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	fleetDeploymentUpdateID          string
	fleetDeploymentUpdateName        string
	fleetDeploymentUpdateDescription string
)

var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "fleet-deployment-update",
	Short:   "Update an existing fleet deployment",
	Long:    "Update the details of an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-deployment-update --id <deploymentId> --name new-name --description new-description",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentUpdateInput{
			Name:        fleetDeploymentUpdateName,
			Description: fleetDeploymentUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetDeploymentWithContext(utils.SignalCtx, input, fleetDeploymentUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFleetDeploymentUpdate)
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateID, "id", "", "ID of the fleet deployment to update")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateName, "name", "", "New name for the fleet deployment")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateDescription, "description", "", "New description for the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("id"))
}
