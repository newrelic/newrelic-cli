package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "update-deployment",
	Short:   "Update an existing fleet deployment",
	Long:    "Update an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol update-deployment --deployment-id <deploymentId> --name new-name",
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

var (
	fleetDeploymentUpdateID          string
	fleetDeploymentUpdateName        string
	fleetDeploymentUpdateDescription string
)

func init() {
	Command.AddCommand(CmdFleetDeploymentUpdate)
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateID, "deployment-id", "", "The ID of the fleet deployment to update")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateName, "name", "", "The new name of the fleet deployment")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateDescription, "description", "", "The new description of the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("deployment-id"))
}
