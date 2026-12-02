package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	linkAccountID     int
	linkAccountsInput cloud.CloudLinkCloudAccountsInput
)

var CmdLinkAccount = &cobra.Command{
	Use:     "link-account",
	Short:   "Link a cloud account to a New Relic account",
	Long:    "Link a cloud provider account to the specified New Relic account.",
	Example: "newrelic cloud link-account --accountId 12345",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Cloud.CloudLinkAccountWithContext(utils.SignalCtx, linkAccountID, linkAccountsInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLinkAccount)
	CmdLinkAccount.Flags().IntVar(&linkAccountID, "accountId", 0, "The New Relic account ID")
	utils.LogIfError(CmdLinkAccount.MarkFlagRequired("accountId"))
}
