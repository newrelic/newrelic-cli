package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	configureIntegrationAccountID int

	// AWS fields
	awsLinkedAccountId          int
	awsInventoryPollingInterval int
	awsMetricsPollingInterval   int

	// AwsEuSovereign fields
	awsEuSovereignLinkedAccountId          int
	awsEuSovereignInventoryPollingInterval int
	awsEuSovereignMetricsPollingInterval   int

	// AwsGovcloud fields
	awsGovcloudLinkedAccountId          int
	awsGovcloudInventoryPollingInterval int
	awsGovcloudMetricsPollingInterval   int

	// Azure fields
	azureLinkedAccountId          int
	azureInventoryPollingInterval int
	azureMetricsPollingInterval   int

	// GCP fields
	gcpLinkedAccountId          int
	gcpInventoryPollingInterval int
	gcpMetricsPollingInterval   int

	// OCI fields
	ociLinkedAccountId          int
	ociInventoryPollingInterval int
	ociMetricsPollingInterval   int
)

var CmdConfigureIntegration = &cobra.Command{
	Use:     "configure-integration",
	Short:   "Configure a cloud integration",
	Long:    "Configure a cloud integration for the specified New Relic account.",
	Example: `newrelic cloud configure-integration --accountId 12345 --awsLinkedAccountId 67890 --awsMetricsPollingInterval 300`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		integrations := cloud.CloudIntegrationsInput{
			Aws: cloud.CloudAwsIntegrationsInput{
				Billing: []cloud.CloudBillingIntegrationInput{
					{
						LinkedAccountId:          awsLinkedAccountId,
						InventoryPollingInterval: awsInventoryPollingInterval,
						MetricsPollingInterval:   awsMetricsPollingInterval,
					},
				},
			},
		}

		result, err := client.NRClient.Cloud.CloudConfigureIntegrationWithContext(utils.SignalCtx, configureIntegrationAccountID, integrations)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdConfigureIntegration)

	CmdConfigureIntegration.Flags().IntVar(&configureIntegrationAccountID, "accountId", 0, "The New Relic account ID")
	utils.LogIfError(CmdConfigureIntegration.MarkFlagRequired("accountId"))

	CmdConfigureIntegration.Flags().IntVar(&awsLinkedAccountId, "awsLinkedAccountId", 0, "The linked AWS account ID")
	CmdConfigureIntegration.Flags().IntVar(&awsInventoryPollingInterval, "awsInventoryPollingInterval", 0, "The inventory polling interval for AWS integrations")
	CmdConfigureIntegration.Flags().IntVar(&awsMetricsPollingInterval, "awsMetricsPollingInterval", 0, "The metrics polling interval for AWS integrations")

	CmdConfigureIntegration.Flags().IntVar(&awsEuSovereignLinkedAccountId, "awsEuSovereignLinkedAccountId", 0, "The linked AWS EU Sovereign account ID")
	CmdConfigureIntegration.Flags().IntVar(&awsEuSovereignInventoryPollingInterval, "awsEuSovereignInventoryPollingInterval", 0, "The inventory polling interval for AWS EU Sovereign integrations")
	CmdConfigureIntegration.Flags().IntVar(&awsEuSovereignMetricsPollingInterval, "awsEuSovereignMetricsPollingInterval", 0, "The metrics polling interval for AWS EU Sovereign integrations")

	CmdConfigureIntegration.Flags().IntVar(&awsGovcloudLinkedAccountId, "awsGovcloudLinkedAccountId", 0, "The linked AWS GovCloud account ID")
	CmdConfigureIntegration.Flags().IntVar(&awsGovcloudInventoryPollingInterval, "awsGovcloudInventoryPollingInterval", 0, "The inventory polling interval for AWS GovCloud integrations")
	CmdConfigureIntegration.Flags().IntVar(&awsGovcloudMetricsPollingInterval, "awsGovcloudMetricsPollingInterval", 0, "The metrics polling interval for AWS GovCloud integrations")

	CmdConfigureIntegration.Flags().IntVar(&azureLinkedAccountId, "azureLinkedAccountId", 0, "The linked Azure account ID")
	CmdConfigureIntegration.Flags().IntVar(&azureInventoryPollingInterval, "azureInventoryPollingInterval", 0, "The inventory polling interval for Azure integrations")
	CmdConfigureIntegration.Flags().IntVar(&azureMetricsPollingInterval, "azureMetricsPollingInterval", 0, "The metrics polling interval for Azure integrations")

	CmdConfigureIntegration.Flags().IntVar(&gcpLinkedAccountId, "gcpLinkedAccountId", 0, "The linked GCP account ID")
	CmdConfigureIntegration.Flags().IntVar(&gcpInventoryPollingInterval, "gcpInventoryPollingInterval", 0, "The inventory polling interval for GCP integrations")
	CmdConfigureIntegration.Flags().IntVar(&gcpMetricsPollingInterval, "gcpMetricsPollingInterval", 0, "The metrics polling interval for GCP integrations")

	CmdConfigureIntegration.Flags().IntVar(&ociLinkedAccountId, "ociLinkedAccountId", 0, "The linked OCI account ID")
	CmdConfigureIntegration.Flags().IntVar(&ociInventoryPollingInterval, "ociInventoryPollingInterval", 0, "The inventory polling interval for OCI integrations")
	CmdConfigureIntegration.Flags().IntVar(&ociMetricsPollingInterval, "ociMetricsPollingInterval", 0, "The metrics polling interval for OCI integrations")
}
