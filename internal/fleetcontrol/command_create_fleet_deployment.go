package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	createFleetDeploymentFleetID     string
	createFleetDeploymentName        string
	createFleetDeploymentDescription string
)

// CmdCreateFleetDeployment creates a new fleet deployment.
var CmdCreateFleetDeployment = &cobra.Command{
	Use:     "create-fleet-deployment",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment for the specified fleet entity.",
	Example: "newrelic fleetcontrol create-fleet-deployment --fleetId <fleetId> --name my-deployment --description \"My deployment\"",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     createFleetDeploymentFleetID,
			Name:        createFleetDeploymentName,
			Description: createFleetDeploymentDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetDeploymentWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateFleetDeployment)
	CmdCreateFleetDeployment.Flags().StringVar(&createFleetDeploymentFleetID, "fleetId", "", "The fleet entity ID to create the deployment for")
	CmdCreateFleetDeployment.Flags().StringVar(&createFleetDeploymentName, "name", "", "The name of the fleet deployment")
	CmdCreateFleetDeployment.Flags().StringVar(&createFleetDeploymentDescription, "description", "", "The description of the fleet deployment")
	utils.LogIfError(CmdCreateFleetDeployment.MarkFlagRequired("fleetId"))
}
