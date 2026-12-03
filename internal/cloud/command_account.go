package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	linkAccountAccountID int
	linkAccountARN       string
	linkAccountName      string
)

var CmdLinkAccount = &cobra.Command{
	Use:     "link-account",
	Short:   "Link a cloud account to a New Relic account",
	Long:    "Link a cloud provider account to the specified New Relic account.",
	Example: `newrelic cloud link-account --accountId 12345 --arn arn:aws:iam::123456789012:role/NewRelicRole --name my-aws-account`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accounts := cloud.CloudLinkCloudAccountsInput{
			Aws: []cloud.CloudAwsLinkAccountInput{
				{
					Arn:  linkAccountARN,
					Name: linkAccountName,
				},
			},
		}

		result, err := client.NRClient.Cloud.CloudLinkAccountWithContext(utils.SignalCtx, linkAccountAccountID, accounts)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLinkAccount)

	CmdLinkAccount.Flags().IntVar(&linkAccountAccountID, "accountId", 0, "The New Relic account ID")
	utils.LogIfError(CmdLinkAccount.MarkFlagRequired("accountId"))

	CmdLinkAccount.Flags().StringVar(&linkAccountARN, "arn", "", "The ARN of the IAM role for the AWS account")
	utils.LogIfError(CmdLinkAccount.MarkFlagRequired("arn"))

	CmdLinkAccount.Flags().StringVar(&linkAccountName, "name", "", "The name to assign to the linked cloud account")
	utils.LogIfError(CmdLinkAccount.MarkFlagRequired("name"))
}
