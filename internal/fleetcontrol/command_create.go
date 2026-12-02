package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	fleetCreateName              string
	fleetCreateManagedEntityType string
	fleetCreateDescription       string
	fleetCreateProduct           string
	fleetCreateScopeID           string
	fleetCreateScopeType         string
	fleetCreateOperatingSystem   string

	fleetDeploymentCreateFleetID     string
	fleetDeploymentCreateName        string
	fleetDeploymentCreateDescription string

	fleetUpdateID          string
	fleetUpdateName        string
	fleetUpdateDescription string

	fleetDeploymentUpdateID          string
	fleetDeploymentUpdateName        string
	fleetDeploymentUpdateDescription string
)

// CmdFleetCreate creates a new fleet entity.
var CmdFleetCreate = &cobra.Command{
	Use:     "fleet-create",
	Short:   "Create a new fleet entity",
	Long:    "Create a new fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-create --name my-fleet --managed-entity-type HOST --scope-id <orgId> --scope-type ORGANIZATION",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetEntityCreateInput{
			Name:              fleetCreateName,
			ManagedEntityType: fleetcontrol.FleetControlManagedEntityType(fleetCreateManagedEntityType),
			Description:       fleetCreateDescription,
			Product:           fleetCreateProduct,
		}
		if fleetCreateScopeID != "" || fleetCreateScopeType != "" {
			input.Scope = fleetcontrol.FleetControlScopedReferenceInput{
				ID:   fleetCreateScopeID,
				Type: fleetcontrol.FleetControlEntityScope(fleetCreateScopeType),
			}
		}
		if fleetCreateOperatingSystem != "" {
			osInput := fleetcontrol.FleetControlOperatingSystemCreateInput{
				Type: fleetcontrol.FleetControlOperatingSystemType(fleetCreateOperatingSystem),
			}
			input.OperatingSystem = &osInput
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

// CmdFleetUpdate updates an existing fleet entity.
var CmdFleetUpdate = &cobra.Command{
	Use:     "fleet-update",
	Short:   "Update an existing fleet entity",
	Long:    "Update an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-update --id <fleetId> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		fleetUpdate := fleetcontrol.FleetControlUpdateFleetEntityInput{
			Name:        fleetUpdateName,
			Description: fleetUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetWithContext(utils.SignalCtx, fleetUpdate, fleetUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

// CmdFleetDeploymentCreate creates a new fleet deployment.
var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "deployment-create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment-create --fleet-id <fleetId> --name my-deployment",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     fleetDeploymentCreateFleetID,
			Name:        fleetDeploymentCreateName,
			Description: fleetDeploymentCreateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetDeploymentWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

// CmdFleetDeploymentUpdate updates an existing fleet deployment.
var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "deployment-update",
	Short:   "Update an existing fleet deployment",
	Long:    "Update an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment-update --deployment-id <deploymentId> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		fleetDeploymentUpdate := fleetcontrol.FleetControlFleetDeploymentUpdateInput{
			Name:        fleetDeploymentUpdateName,
			Description: fleetDeploymentUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetDeploymentWithContext(utils.SignalCtx, fleetDeploymentUpdate, fleetDeploymentUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFleetCreate)
	CmdFleetCreate.Flags().StringVar(&fleetCreateName, "name", "", "Name of the fleet entity")
	CmdFleetCreate.Flags().StringVar(&fleetCreateManagedEntityType, "managed-entity-type", "", "Type of entity the fleet will manage (APPLICATION, HOST, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateDescription, "description", "", "Description of the fleet entity")
	CmdFleetCreate.Flags().StringVar(&fleetCreateProduct, "product", "", "Fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeID, "scope-id", "", "Scope ID of the fleet entity")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeType, "scope-type", "", "Scope type of the fleet entity (ACCOUNT, ORGANIZATION)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateOperatingSystem, "operating-system", "", "Operating system type for HOST fleets (LINUX, WINDOWS)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managed-entity-type"))

	Command.AddCommand(CmdFleetUpdate)
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateID, "id", "", "ID of the fleet entity to update")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateName, "name", "", "New name for the fleet entity")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateDescription, "description", "", "New description for the fleet entity")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))

	Command.AddCommand(CmdFleetDeploymentCreate)
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateFleetID, "fleet-id", "", "ID of the fleet to create the deployment for")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateName, "name", "", "Name of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateDescription, "description", "", "Description of the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleet-id"))

	Command.AddCommand(CmdFleetDeploymentUpdate)
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateID, "deployment-id", "", "ID of the fleet deployment to update")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateName, "name", "", "New name for the fleet deployment")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateDescription, "description", "", "New description for the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("deployment-id"))
}
