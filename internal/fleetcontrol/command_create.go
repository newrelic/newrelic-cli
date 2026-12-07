package fleetcontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

var (
	// Fleet create flags
	createFleetName              string
	createFleetDescription       string
	createFleetManagedEntityType string
	createFleetProduct           string
	createFleetScopeID           string
	createFleetScopeType         string
	createFleetOSType            string

	// Fleet deployment create flags
	createDeploymentFleetID     string
	createDeploymentName        string
	createDeploymentDescription string
	createDeploymentScopeID     string
	createDeploymentScopeType   string

	// Fleet update flags
	updateFleetID          string
	updateFleetName        string
	updateFleetDescription string

	// Fleet deployment update flags
	updateDeploymentID          string
	updateDeploymentName        string
	updateDeploymentDescription string
)

var CmdFleetCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new fleet entity",
	Long:    "Create a new fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet create --name my-fleet --managedEntityType HOST",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetEntityCreateInput{
			Name:              createFleetName,
			Description:       createFleetDescription,
			ManagedEntityType: fleetcontrol.FleetControlManagedEntityType(createFleetManagedEntityType),
			Product:           createFleetProduct,
		}
		if createFleetScopeID != "" || createFleetScopeType != "" {
			input.Scope = fleetcontrol.FleetControlScopedReferenceInput{
				ID:   createFleetScopeID,
				Type: fleetcontrol.FleetControlEntityScope(createFleetScopeType),
			}
		}
		if createFleetOSType != "" {
			osInput := fleetcontrol.FleetControlOperatingSystemCreateInput{
				Type: fleetcontrol.FleetControlOperatingSystemType(createFleetOSType),
			}
			input.OperatingSystem = &osInput
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

var CmdFleetUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing fleet entity",
	Long:    "Update an existing fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet update --id <fleetID> --name new-name",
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

var CmdDeploymentCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment create --fleetId <fleetID> --name my-deployment",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     createDeploymentFleetID,
			Name:        createDeploymentName,
			Description: createDeploymentDescription,
		}
		if createDeploymentScopeID != "" || createDeploymentScopeType != "" {
			input.Scope = fleetcontrol.FleetControlScopedReferenceInput{
				ID:   createDeploymentScopeID,
				Type: fleetcontrol.FleetControlEntityScope(createDeploymentScopeType),
			}
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetDeploymentWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

var CmdDeploymentUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing fleet deployment",
	Long:    "Update an existing fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment update --id <deploymentID> --name new-name",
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
	// Fleet create
	cmdFleet.AddCommand(CmdFleetCreate)
	CmdFleetCreate.Flags().StringVar(&createFleetName, "name", "", "Name of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetDescription, "description", "", "Description of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetManagedEntityType, "managedEntityType", "", "Type of entity the fleet will manage (HOST, APPLICATION, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&createFleetProduct, "product", "", "Fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeID, "scopeId", "", "Scope ID for the fleet entity")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeType, "scopeType", "", "Scope type for the fleet entity (ACCOUNT, ORGANIZATION)")
	CmdFleetCreate.Flags().StringVar(&createFleetOSType, "osType", "", "Operating system type for HOST fleets (LINUX, WINDOWS)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managedEntityType"))

	// Fleet update
	cmdFleet.AddCommand(CmdFleetUpdate)
	CmdFleetUpdate.Flags().StringVar(&updateFleetID, "id", "", "ID of the fleet to update")
	CmdFleetUpdate.Flags().StringVar(&updateFleetName, "name", "", "New name for the fleet")
	CmdFleetUpdate.Flags().StringVar(&updateFleetDescription, "description", "", "New description for the fleet")
	utils.LogIfError(CmdFleetUpdate.MarkFlagRequired("id"))

	// Deployment create
	cmdDeployment.AddCommand(CmdDeploymentCreate)
	CmdDeploymentCreate.Flags().StringVar(&createDeploymentFleetID, "fleetId", "", "ID of the fleet for this deployment")
	CmdDeploymentCreate.Flags().StringVar(&createDeploymentName, "name", "", "Name of the deployment")
	CmdDeploymentCreate.Flags().StringVar(&createDeploymentDescription, "description", "", "Description of the deployment")
	CmdDeploymentCreate.Flags().StringVar(&createDeploymentScopeID, "scopeId", "", "Scope ID for the deployment")
	CmdDeploymentCreate.Flags().StringVar(&createDeploymentScopeType, "scopeType", "", "Scope type for the deployment (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdDeploymentCreate.MarkFlagRequired("fleetId"))

	// Deployment update
	cmdDeployment.AddCommand(CmdDeploymentUpdate)
	CmdDeploymentUpdate.Flags().StringVar(&updateDeploymentID, "id", "", "ID of the deployment to update")
	CmdDeploymentUpdate.Flags().StringVar(&updateDeploymentName, "name", "", "New name for the deployment")
	CmdDeploymentUpdate.Flags().StringVar(&updateDeploymentDescription, "description", "", "New description for the deployment")
	utils.LogIfError(CmdDeploymentUpdate.MarkFlagRequired("id"))
}
