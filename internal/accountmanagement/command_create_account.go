package accountmanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/accountmanagement"
)

var (
	createName           string
	createOrganizationId int
	createRegionCode     string
)

var CmdAccountManagementCreateAccount = &cobra.Command{
	Use:   "create-account",
	Short: "Create accountmanagement",
	Long:  `Create accountmanagement via the New Relic API.`,
	Example: `# Create accountmanagement
newrelic accountmanagement create

# Create with --name
newrelic accountmanagement create --name value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := accountmanagement.AccountManagementCreateInput{
			Name:           createName,
			OrganizationId: createOrganizationId,
			RegionCode:     createRegionCode,
		}
		result, err := client.NRClient.AccountManagement.AccountManagementCreateAccountWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAccountManagementCreateAccount)
	CmdAccountManagementCreateAccount.Flags().StringVar(&createName, "name", "", "the name of the account")
	CmdAccountManagementCreateAccount.Flags().IntVar(&createOrganizationId, "organizationId", 0, "the id of the managed organization where the account will be created")
	CmdAccountManagementCreateAccount.Flags().StringVar(&createRegionCode, "regionCode", "", "the data center region for the account")
	utils.LogIfError(CmdAccountManagementCreateAccount.MarkFlagRequired("name"))
}
