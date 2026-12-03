package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	updateAwsConnectionID          string
	updateAwsConnectionVersion     int
	updateAwsConnectionName        string
	updateAwsConnectionDescription string
	updateAwsConnectionEnabled     bool
	updateAwsConnectionExternalId  string
	updateAwsConnectionRegion      string
	updateAwsConnectionRoleArn     string
	updateAwsConnectionScopeID     string
	updateAwsConnectionScopeType   string
)

var CmdUpdateAwsConnection = &cobra.Command{
	Use:   "update-aws-connection",
	Short: "Update an existing AWS connection entity",
	Long:  "Update an existing AWS connection entity in New Relic entity management.",
	Example: `newrelic federatedlogs update-aws-connection --id <id> --version 1 --name my-connection
newrelic federatedlogs update-aws-connection --id <id> --version 1 --name my-connection --region us-east-1 --roleArn arn:aws:iam::123456789012:role/MyRole`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.EntityManagementAwsConnectionEntityUpdateInput{
			Name:        updateAwsConnectionName,
			Description: updateAwsConnectionDescription,
			ExternalId:  updateAwsConnectionExternalId,
			Region:      updateAwsConnectionRegion,
		}

		if cmd.Flags().Changed("enabled") {
			enabled := updateAwsConnectionEnabled
			input.Enabled = &enabled
		}

		if updateAwsConnectionRoleArn != "" {
			input.Credential = federatedlogs.EntityManagementAwsCredentialsUpdateInput{
				AssumeRole: federatedlogs.EntityManagementAwsAssumeRoleConfigUpdateInput{
					RoleArn: updateAwsConnectionRoleArn,
				},
			}
		}

		if updateAwsConnectionScopeID != "" || updateAwsConnectionScopeType != "" {
			input.Scope = federatedlogs.EntityManagementScopedReferenceInput{
				ID:   updateAwsConnectionScopeID,
				Type: federatedlogs.EntityManagementEntityScope(updateAwsConnectionScopeType),
			}
		}

		result, err := client.NRClient.Federatedlogs.EntityManagementUpdateAwsConnectionWithContext(utils.SignalCtx, input, updateAwsConnectionID, updateAwsConnectionVersion)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateAwsConnection)

	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionID, "id", "", "ID of the AWS connection entity to update")
	CmdUpdateAwsConnection.Flags().IntVar(&updateAwsConnectionVersion, "version", 0, "Version of the AWS connection entity")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionName, "name", "", "Name of the AWS connection entity")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionDescription, "description", "", "Description of the AWS connection entity")
	CmdUpdateAwsConnection.Flags().BoolVar(&updateAwsConnectionEnabled, "enabled", false, "Whether the AWS connection is enabled")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionExternalId, "externalId", "", "External ID for the AWS connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionRegion, "region", "", "AWS region for the connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionRoleArn, "roleArn", "", "ARN of the IAM role to assume for the AWS connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionScopeID, "scopeId", "", "ID of the scope for the AWS connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnectionScopeType, "scopeType", "", "Type of the scope for the AWS connection")

	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("version"))
	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("name"))
}
