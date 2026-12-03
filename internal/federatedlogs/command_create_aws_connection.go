package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	createAwsConnectionName        string
	createAwsConnectionDescription string
	createAwsConnectionEnabled     bool
	createAwsConnectionExternalId  string
	createAwsConnectionRegion      string
	createAwsConnectionRoleArn     string
	createAwsConnectionScopeID     string
	createAwsConnectionScopeType   string
)

var CmdCreateAwsConnection = &cobra.Command{
	Use:   "create-aws-connection",
	Short: "Create a new AWS connection entity",
	Long:  "Create a new AWS connection entity in New Relic entity management.",
	Example: `newrelic federatedlogs create-aws-connection --name my-connection --scopeId <id> --scopeType <type>
newrelic federatedlogs create-aws-connection --name my-connection --region us-east-1 --roleArn arn:aws:iam::123456789012:role/MyRole --scopeId <id> --scopeType <type>`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.EntityManagementAwsConnectionEntityCreateInput{
			Name:        createAwsConnectionName,
			Description: createAwsConnectionDescription,
			ExternalId:  createAwsConnectionExternalId,
			Region:      createAwsConnectionRegion,
		}

		if cmd.Flags().Changed("enabled") {
			enabled := createAwsConnectionEnabled
			input.Enabled = &enabled
		}

		if createAwsConnectionRoleArn != "" {
			input.Credential = federatedlogs.EntityManagementAwsCredentialsCreateInput{
				AssumeRole: federatedlogs.EntityManagementAwsAssumeRoleConfigCreateInput{
					RoleArn: createAwsConnectionRoleArn,
				},
			}
		}

		if createAwsConnectionScopeID != "" || createAwsConnectionScopeType != "" {
			input.Scope = federatedlogs.EntityManagementScopedReferenceInput{
				ID:   createAwsConnectionScopeID,
				Type: federatedlogs.EntityManagementEntityScope(createAwsConnectionScopeType),
			}
		}

		result, err := client.NRClient.Federatedlogs.EntityManagementCreateAwsConnectionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateAwsConnection)

	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionName, "name", "", "Name of the AWS connection entity")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionDescription, "description", "", "Description of the AWS connection entity")
	CmdCreateAwsConnection.Flags().BoolVar(&createAwsConnectionEnabled, "enabled", false, "Whether the AWS connection is enabled")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionExternalId, "externalId", "", "External ID for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionRegion, "region", "", "AWS region for the connection")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionRoleArn, "roleArn", "", "ARN of the IAM role to assume for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionScopeID, "scopeId", "", "ID of the scope for the AWS connection")
	CmdCreateAwsConnection.Flags().StringVar(&createAwsConnectionScopeType, "scopeType", "", "Type of the scope for the AWS connection")

	utils.LogIfError(CmdCreateAwsConnection.MarkFlagRequired("name"))
}
