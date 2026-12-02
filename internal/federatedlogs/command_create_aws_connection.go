package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	awsConnName        string
	awsConnDescription string
	awsConnEnabled     bool
	awsConnExternalId  string
	awsConnRegion      string
	awsConnRoleArn     string
	awsConnScopeID     string
	awsConnScopeType   string
)

var CmdCreateAwsConnection = &cobra.Command{
	Use:   "createAwsConnection",
	Short: "Create a new AWS connection entity",
	Long:  "Create a new AWS connection entity in New Relic entity management.",
	Example: `newrelic federatedlogs createAwsConnection --name my-aws-connection
newrelic federatedlogs createAwsConnection --name my-aws-connection --region us-east-1 --roleArn arn:aws:iam::123456789012:role/MyRole`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.EntityManagementAwsConnectionEntityCreateInput{
			Name:        awsConnName,
			Description: awsConnDescription,
			ExternalId:  awsConnExternalId,
			Region:      awsConnRegion,
		}

		if cmd.Flags().Changed("enabled") {
			input.Enabled = &awsConnEnabled
		}

		if awsConnRoleArn != "" {
			input.Credential = federatedlogs.EntityManagementAwsCredentialsCreateInput{
				AssumeRole: federatedlogs.EntityManagementAwsAssumeRoleConfigCreateInput{
					RoleArn: awsConnRoleArn,
				},
			}
		}

		if awsConnScopeID != "" || awsConnScopeType != "" {
			input.Scope = federatedlogs.EntityManagementScopedReferenceInput{
				ID:   awsConnScopeID,
				Type: federatedlogs.EntityManagementEntityScope(awsConnScopeType),
			}
		}

		result, err := client.NRClient.Federatedlogs.EntityManagementCreateAwsConnectionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateAwsConnection)

	CmdCreateAwsConnection.Flags().StringVar(&awsConnName, "name", "", "Name of the AWS connection entity")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnDescription, "description", "", "Description of the AWS connection entity")
	CmdCreateAwsConnection.Flags().BoolVar(&awsConnEnabled, "enabled", false, "Whether the AWS connection is enabled")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnExternalId, "externalId", "", "External ID for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnRegion, "region", "", "AWS region for the connection")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnRoleArn, "roleArn", "", "ARN of the IAM role to assume for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnScopeID, "scopeId", "", "Scope ID for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&awsConnScopeType, "scopeType", "", "Scope type for the AWS connection")

	utils.LogIfError(CmdCreateAwsConnection.MarkFlagRequired("name"))
}
