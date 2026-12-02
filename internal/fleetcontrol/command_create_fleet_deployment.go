package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "create-deployment",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol create-deployment --fleet-id <fleetId> --name my-deployment",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     fleetDeploymentCreateFleetID,
			Name:        fleetDeploymentCreateName,
			Description: fleetDeploymentCreateDescription,
		}
		if fleetDeploymentCreateScopeID != "" {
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

var (
	fleetDeploymentCreateFleetID     string
	fleetDeploymentCreateName        string
	fleetDeploymentCreateDescription string
	fleetDeploymentCreateScopeID     string
	fleetDeploymentCreateScopeType   string
)

func init() {
	Command.AddCommand(CmdFleetDeploymentCreate)
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateFleetID, "fleet-id", "", "The ID of the fleet entity")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateName, "name", "", "The name of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateDescription, "description", "", "The description of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeID, "scope-id", "", "The scope ID of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeType, "scope-type", "ORGANIZATION", "The scope type of the fleet deployment (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleet-id"))
}
