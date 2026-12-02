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

// CmdFleetDeploymentCreate creates a new fleet deployment
var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "create-deployment",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol create-deployment --fleet-id <fleet-id> --name my-deployment",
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
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateFleetID, "fleet-id", "", "The fleet entity ID")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateName, "name", "", "The fleet deployment name")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateDescription, "description", "", "The fleet deployment description")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeID, "scope-id", "", "The scope ID of the entity")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeType, "scope-type", "", "The scope type of the entity (e.g. ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleet-id"))
}
