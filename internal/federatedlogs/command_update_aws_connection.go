package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	updateAwsConnID          string
	updateAwsConnVersion     int
	updateAwsConnName        string
	updateAwsConnDescription string
	updateAwsConnEnabled     bool
	updateAwsConnExternalId  string
	updateAwsConnRegion      string
	updateAwsConnRoleArn     string
)

var CmdUpdateAwsConnection = &cobra.Command{
	Use:   "updateAwsConnection",
	Short: "Update an existing AWS connection entity",
	Long:  "Update an existing AWS connection entity in New Relic entity management.",
	Example: `newrelic federatedlogs updateAwsConnection --id <entityId> --version 1 --name my-aws-connection
newrelic federatedlogs updateAwsConnection --id <entityId> --version 1 --name my-aws-connection --region us-east-1 --roleArn arn:aws:iam::123456789012:role/MyRole`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.EntityManagementAwsConnectionEntityUpdateInput{
			Name:        updateAwsConnName,
			Description: updateAwsConnDescription,
			ExternalId:  updateAwsConnExternalId,
			Region:      updateAwsConnRegion,
		}

		if cmd.Flags().Changed("enabled") {
			input.Enabled = &updateAwsConnEnabled
		}

		if cmd.Flags().Changed("roleArn") {
			cred := federatedlogs.EntityManagementAwsCredentialsUpdateInput{
				AssumeRole: federatedlogs.EntityManagementAwsAssumeRoleConfigUpdateInput{
					RoleArn: updateAwsConnRoleArn,
				},
			}
			input.Credential = &cred
		}

		result, err := client.NRClient.Federatedlogs.EntityManagementUpdateAwsConnectionWithContext(utils.SignalCtx, input, updateAwsConnID, updateAwsConnVersion)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateAwsConnection)

	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnID, "id", "", "ID of the AWS connection entity to update")
	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("id"))

	CmdUpdateAwsConnection.Flags().IntVar(&updateAwsConnVersion, "version", 0, "Version of the AWS connection entity")
	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("version"))

	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnName, "name", "", "Name of the AWS connection entity")
	utils.LogIfError(CmdUpdateAwsConnection.MarkFlagRequired("name"))

	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnDescription, "description", "", "Description of the AWS connection entity")
	CmdUpdateAwsConnection.Flags().BoolVar(&updateAwsConnEnabled, "enabled", true, "Whether the AWS connection is enabled")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnExternalId, "externalId", "", "External ID for the AWS connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnRegion, "region", "", "AWS region for the connection")
	CmdUpdateAwsConnection.Flags().StringVar(&updateAwsConnRoleArn, "roleArn", "", "ARN of the IAM role to assume for the AWS connection")
}
