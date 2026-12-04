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
)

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
			Scope: fleetcontrol.FleetControlScopedReferenceInput{
				ID:   fleetCreateScopeID,
				Type: fleetcontrol.FleetControlEntityScope(fleetCreateScopeType),
			},
		}
		if fleetCreateOperatingSystem != "" {
			input.OperatingSystem = &fleetcontrol.FleetControlOperatingSystemCreateInput{
				Type: fleetcontrol.FleetControlOperatingSystemType(fleetCreateOperatingSystem),
			}
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetWithContext(utils.SignalCtx, input)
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
}
