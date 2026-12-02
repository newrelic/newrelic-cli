package datamanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/datamanagement"
)

var (
	createAccountID      int
	createName           string
	createOverrideReason string
	createOverrideValue  int
	createQualifier      string
)

var CmdDataManagementCreateAccountLimit = &cobra.Command{
	Use:   "create-account-limit",
	Short: "Create datamanagement",
	Long:  `Create datamanagement via the New Relic API.`,
	Example: `# Create datamanagement
newrelic datamanagement create

# Create with --accountId
newrelic datamanagement create --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := datamanagement.DataManagementAccountLimitInput{
			OverrideReason: createOverrideReason,
			OverrideValue:  createOverrideValue,
			Qualifier:      createQualifier,
		}
		if createName != "" {
			nested := datamanagement.DataManagementLimitLookupInput{}
			nested.Name = createName
			input.Limit = nested
		}
		result, err := client.NRClient.DataManagement.DataManagementCreateAccountLimitWithContext(utils.SignalCtx, createAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDataManagementCreateAccountLimit)
	CmdDataManagementCreateAccountLimit.Flags().IntVar(&createAccountID, "accountId", 0, "accountId")
	CmdDataManagementCreateAccountLimit.Flags().StringVar(&createName, "name", "", "limit name")
	CmdDataManagementCreateAccountLimit.Flags().StringVar(&createOverrideReason, "overrideReason", "", "the reason for the override")
	CmdDataManagementCreateAccountLimit.Flags().IntVar(&createOverrideValue, "overrideValue", 0, "the value which should be applied to the account")
	CmdDataManagementCreateAccountLimit.Flags().StringVar(&createQualifier, "qualifier", "", "optional qualifier for limit override")
	utils.LogIfError(CmdDataManagementCreateAccountLimit.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdDataManagementCreateAccountLimit.MarkFlagRequired("overrideReason"))
	utils.LogIfError(CmdDataManagementCreateAccountLimit.MarkFlagRequired("overrideValue"))
}
