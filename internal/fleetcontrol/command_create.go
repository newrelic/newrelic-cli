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

// CmdFleetDeploymentCreate creates a new fleet deployment
var CmdFleetDeploymentCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new fleet deployment",
	Long:    "Create a new fleet deployment in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol deployment create --fleetId <fleet-id> --name my-deployment",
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

func init() {
	// Register fleet create under cmdFleet
	cmdFleet.AddCommand(CmdFleetCreate)
	CmdFleetCreate.Flags().StringVar(&createFleetName, "name", "", "The name of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetDescription, "description", "", "The description of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetManagedEntityType, "managedEntityType", "", "The type of entity the fleet will manage (APPLICATION, HOST, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&createFleetProduct, "product", "", "The fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeID, "scopeId", "", "The scope ID of the fleet")
	CmdFleetCreate.Flags().StringVar(&createFleetScopeType, "scopeType", "", "The scope type of the fleet (ACCOUNT, ORGANIZATION)")
	CmdFleetCreate.Flags().StringVar(&createFleetOSType, "osType", "", "The operating system type (LINUX, WINDOWS)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managedEntityType"))

	// Register deployment create under cmdDeployment
	cmdDeployment.AddCommand(CmdFleetDeploymentCreate)
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentFleetID, "fleetId", "", "The fleet entity ID")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentName, "name", "", "The name of the deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentDescription, "description", "", "The description of the deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentScopeID, "scopeId", "", "The scope ID of the deployment")
	CmdFleetDeploymentCreate.Flags().StringVar(&createDeploymentScopeType, "scopeType", "", "The scope type of the deployment (ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetDeploymentCreate.MarkFlagRequired("fleetId"))
}
