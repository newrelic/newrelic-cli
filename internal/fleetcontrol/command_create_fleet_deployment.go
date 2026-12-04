package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	fleetDeploymentCreateFleetID     string
	fleetDeploymentCreateName        string
	fleetDeploymentCreateDescription string
	fleetDeploymentCreateScopeID     string
	fleetDeploymentCreateScopeType   string
)

var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "fleet-deployment-create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-deployment-create --fleet-id <fleetId> --name my-deployment",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     fleetDeploymentCreateFleetID,
			Name:        fleetDeploymentCreateName,
			Description: fleetDeploymentCreateDescription,
		}
		if fleetDeploymentCreateScopeID != "" || fleetDeploymentCreateScopeType != "" {
			input.Scope = fleetcontrol.FleetControlScopedReferenceInput{
				ID:   fleetDeploymentCreateScopeID,
				Type: fleetcontrol.FleetControlEntityScope(fleetDeploymentCreateScopeType),
			}
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetDeploymentWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFleetDeploymentCreate)
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateFleetID, "fleet-id", "", "ID of the fleet entity for this deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateName, "name", "", "Name of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateDescription, "description", "", "Description of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeID, "scope-id", "", "Scope ID for the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeType, "scope-type", "", "Scope type for the fleet deployment (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleet-id"))
}
