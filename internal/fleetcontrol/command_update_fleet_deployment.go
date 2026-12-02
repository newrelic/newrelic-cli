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

// CmdFleetDeploymentUpdate updates an existing fleet deployment
var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "update-deployment",
	Short:   "Update an existing fleet deployment",
	Long:    "Update the details of an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol update-deployment --id <deployment-id> --name new-name",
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
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateID, "id", "", "The fleet deployment entity ID")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateName, "name", "", "The fleet deployment name")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateDescription, "description", "", "The fleet deployment description")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("id"))
}
