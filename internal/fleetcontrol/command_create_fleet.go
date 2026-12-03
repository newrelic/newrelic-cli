package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	// fleet create flags
	fleetCreateName              string
	fleetCreateManagedEntityType string
	fleetCreateDescription       string
	fleetCreateProduct           string
	fleetCreateScopeID           string
	fleetCreateScopeType         string
	fleetCreateOSType            string

	// fleet update flags
	fleetUpdateID          string
	fleetUpdateName        string
	fleetUpdateDescription string

	// fleet deployment create flags
	fleetDeploymentCreateFleetID     string
	fleetDeploymentCreateName        string
	fleetDeploymentCreateDescription string
	fleetDeploymentCreateScopeID     string
	fleetDeploymentCreateScopeType   string

	// fleet deployment update flags
	fleetDeploymentUpdateID          string
	fleetDeploymentUpdateName        string
	fleetDeploymentUpdateDescription string
)

// CmdFleetCreate creates a new fleet entity.
var CmdFleetCreate = &cobra.Command{
	Use:     "fleet-create",
	Short:   "Create a new fleet entity",
	Long:    "Create a new fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-create --name my-fleet --managed-entity-type HOST --scope-id <orgID> --scope-type ORGANIZATION",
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
		if fleetCreateOSType != "" {
			osInput := fleetcontrol.FleetControlOperatingSystemCreateInput{
				Type: fleetcontrol.FleetControlOperatingSystemType(fleetCreateOSType),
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
	Long:    "Update the details of an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-update --id <fleetID> --name new-name --description updated-description",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		updateInput := fleetcontrol.FleetControlUpdateFleetEntityInput{
			Name:        fleetUpdateName,
			Description: fleetUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetWithContext(utils.SignalCtx, updateInput, fleetUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

// CmdFleetDeploymentCreate creates a new fleet deployment.
var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "fleet-deployment-create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-deployment-create --fleet-id <fleetID> --name my-deployment",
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

// CmdFleetDeploymentUpdate updates an existing fleet deployment.
var CmdFleetDeploymentUpdate = &cobra.Command{
	Use:     "fleet-deployment-update",
	Short:   "Update an existing fleet deployment",
	Long:    "Update the details of an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet-deployment-update --deployment-id <deploymentID> --name new-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		updateInput := fleetcontrol.FleetControlFleetDeploymentUpdateInput{
			Name:        fleetDeploymentUpdateName,
			Description: fleetDeploymentUpdateDescription,
		}
		result, err := client.NRClient.FleetControl.FleetControlUpdateFleetDeploymentWithContext(utils.SignalCtx, updateInput, fleetDeploymentUpdateID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFleetCreate)
	CmdFleetCreate.Flags().StringVar(&fleetCreateName, "name", "", "Name of the fleet")
	CmdFleetCreate.Flags().StringVar(&fleetCreateManagedEntityType, "managed-entity-type", "", "Type of entity the fleet will manage (HOST, APPLICATION, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateDescription, "description", "", "Description of the fleet")
	CmdFleetCreate.Flags().StringVar(&fleetCreateProduct, "product", "", "Fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeID, "scope-id", "", "Scope ID of the fleet entity")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeType, "scope-type", "", "Scope type of the fleet entity (ACCOUNT, ORGANIZATION)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateOSType, "operating-system", "", "Operating system type for HOST fleets (LINUX, WINDOWS)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managed-entity-type"))

	Command.AddCommand(CmdFleetUpdate)
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateID, "id", "", "ID of the fleet to update")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateName, "name", "", "New name for the fleet")
	CmdFleetUpdate.Flags().StringVar(&fleetUpdateDescription, "description", "", "New description for the fleet")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))

	Command.AddCommand(CmdFleetDeploymentCreate)
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateFleetID, "fleet-id", "", "ID of the fleet for this deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateName, "name", "", "Name of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateDescription, "description", "", "Description of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeID, "scope-id", "", "Scope ID of the deployment entity")
	CmdFleetDeploymentCreate.Flags().StringVar(&fleetDeploymentCreateScopeType, "scope-type", "", "Scope type of the deployment entity (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleet-id"))

	Command.AddCommand(CmdFleetDeploymentUpdate)
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateID, "deployment-id", "", "ID of the fleet deployment to update")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateName, "name", "", "New name for the fleet deployment")
	CmdFleetDeploymentUpdate.Flags().StringVar(&fleetDeploymentUpdateDescription, "description", "", "New description for the fleet deployment")
	utils.LogIfError(CmdFleetDeploymentUpdate.MarkFlagRequired("deployment-id"))
}
