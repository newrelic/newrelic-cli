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
)

// CmdFleetCreate creates a new fleet entity
var CmdFleetCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new fleet entity",
	Long:    "Create a new fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol fleet create --name my-fleet --managedEntityType HOST --scopeId <orgId> --scopeType ORGANIZATION",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetEntityCreateInput{
			Name:              createFleetName,
			Description:       createFleetDescription,
			ManagedEntityType: fleetcontrol.FleetControlManagedEntityType(createFleetManagedEntityType),
			Product:           createFleetProduct,
			Scope: fleetcontrol.FleetControlScopedReferenceInput{
				ID:   createFleetScopeID,
				Type: fleetcontrol.FleetControlEntityScope(createFleetScopeType),
			},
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

// CmdFleetDeploymentCreate creates a new fleet deployment
var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment create --fleetId <fleetId> --name my-deployment --scopeId <orgId> --scopeType ORGANIZATION",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetDeploymentCreateInput{
			FleetId:     createDeploymentFleetID,
			Name:        createDeploymentName,
			Description: createDeploymentDescription,
			Scope: fleetcontrol.FleetControlScopedReferenceInput{
				ID:   createDeploymentScopeID,
				Type: fleetcontrol.FleetControlEntityScope(createDeploymentScopeType),
			},
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetDeploymentWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	// Register fleet create under cmdFleet
	cmdFleet.AddCommand(CmdFleetCreate)

	CmdFleetCreate.Flags().StringVar(&createFleetName, "name", "", "Name of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetDescription, "description", "", "Description of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetManagedEntityType, "managedEntityType", "", "Type of entity the fleet will manage (HOST, APPLICATION, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&createFleetProduct, "product", "", "Fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeID, "scopeId", "", "Scope ID of the fleet entity")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeType, "scopeType", "", "Scope type of the fleet entity (ACCOUNT, ORGANIZATION)")
	CmdFleetCreate.Flags().StringVar(&createFleetOSType, "osType", "", "Operating system type for HOST fleets (LINUX, WINDOWS)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managedEntityType"))

	// Register deployment create under cmdDeployment
	cmdDeployment.AddCommand(CmdFleetDeploymentCreate)

	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentFleetID, "fleetId", "", "Fleet entity ID for the deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentName, "name", "", "Name of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentDescription, "description", "", "Description of the fleet deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentScopeID, "scopeId", "", "Scope ID of the deployment entity")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentScopeType, "scopeType", "", "Scope type of the deployment entity (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleetId"))
}
