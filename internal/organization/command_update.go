package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/organization"
)

var (
	updateName           string
	updateOrganizationId string
)

var CmdOrganizationUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update organization",
	Long:  `Update organization via the New Relic API.`,
	Example: `# Update organization
newrelic organization update

# Update with --name
newrelic organization update --name value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := organization.OrganizationUpdateInput{
			Name: updateName,
		}
		result, err := client.NRClient.Organization.OrganizationUpdateWithContext(utils.SignalCtx, input, updateOrganizationId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationUpdate)
	CmdOrganizationUpdate.Flags().StringVar(&updateName, "name", "", "the new name for the organization")
	CmdOrganizationUpdate.Flags().StringVar(&updateOrganizationId, "organizationId", "", "organizationId")
	utils.LogIfError(CmdOrganizationUpdate.MarkFlagRequired("organizationId"))
}
