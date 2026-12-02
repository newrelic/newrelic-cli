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
	fleetCreateOperatingSystem   string
	fleetCreateScopeID           string
	fleetCreateScopeType         string
)

// CmdFleetCreate creates a new fleet entity
var CmdFleetCreate = &cobra.Command{
	Use:     "create-fleet",
	Short:   "Create a new fleet entity",
	Long:    "Create a new fleet entity in New Relic Fleet Control.",
	Example: "newrelic fleetcontrol create-fleet --name my-fleet --managed-entity-type HOST",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := fleetcontrol.FleetControlFleetEntityCreateInput{
			Name:              fleetCreateName,
			ManagedEntityType: fleetcontrol.FleetControlManagedEntityType(fleetCreateManagedEntityType),
			Description:       fleetCreateDescription,
			Product:           fleetCreateProduct,
		}
		if fleetCreateOperatingSystem != "" {
			input.OperatingSystem = &fleetcontrol.FleetControlOperatingSystemCreateInput{
				Type: fleetcontrol.FleetControlOperatingSystemType(fleetCreateOperatingSystem),
			}
		}
		if fleetCreateScopeID != "" || fleetCreateScopeType != "" {
			input.Scope = fleetcontrol.FleetControlScopedReferenceInput{
				ID:   fleetCreateScopeID,
				Type: fleetcontrol.FleetControlEntityScope(fleetCreateScopeType),
			}
		}
		result, err := client.NRClient.FleetControl.FleetControlCreateFleetWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFleetCreate)
	CmdFleetCreate.Flags().StringVar(&fleetCreateName, "name", "", "The fleet entity name")
	CmdFleetCreate.Flags().StringVar(&fleetCreateManagedEntityType, "managed-entity-type", "", "The type of entity the fleet will manage (e.g. HOST, APPLICATION, KUBERNETESCLUSTER)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateDescription, "description", "", "The fleet entity description")
	CmdFleetCreate.Flags().StringVar(&fleetCreateProduct, "product", "", "The fleet specific product type")
	CmdFleetCreate.Flags().StringVar(&fleetCreateOperatingSystem, "operating-system", "", "The operating system type of the managed entities (e.g. LINUX, WINDOWS)")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeID, "scope-id", "", "The scope ID of the entity")
	CmdFleetCreate.Flags().StringVar(&fleetCreateScopeType, "scope-type", "", "The scope type of the entity (e.g. ACCOUNT, ORGANIZATION)")
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdFleetCreate.MarkFlagRequired("managed-entity-type"))
}
