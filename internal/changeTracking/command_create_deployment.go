package changeTracking

import (
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/changetracking"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrtime"
)

var (
	deploymentEntityGUID      string
	deploymentVersion         string
	deploymentChangelog       string
	deploymentCommit          string
	deploymentDeepLink        string
	deploymentType            string
	deploymentDescription     string
	deploymentGroupID         string
	deploymentTimestamp       int64
	deploymentUser            string
	deploymentValidationFlags []string
)

var CmdChangeTrackingCreateDeployment = &cobra.Command{
	Use:   "createDeployment",
	Short: "Create a New Relic change tracking deployment marker",
	Long:  "Create a new deployment record in NRDB and its associated deployment marker for a New Relic entity.",
	Example: `newrelic changeTracking createDeployment --entityGuid <GUID> --version "1.2.3" --validationFlags FAIL_ON_FIELD_LENGTH
newrelic changeTracking createDeployment --entityGuid <GUID> --version "1.2.3" --changelog "https://example.com/changelog" --commit "abc123" --user "ci-bot" --validationFlags FAIL_ON_FIELD_LENGTH`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		deployment := changetracking.ChangeTrackingDeploymentInput{
			EntityGUID:     common.EntityGUID(deploymentEntityGUID),
			Version:        deploymentVersion,
			Changelog:      deploymentChangelog,
			Commit:         deploymentCommit,
			DeepLink:       deploymentDeepLink,
			DeploymentType: changetracking.ChangeTrackingDeploymentType(deploymentType),
			Description:    deploymentDescription,
			GroupId:        deploymentGroupID,
			User:           deploymentUser,
		}

		if deploymentTimestamp == 0 {
			deployment.Timestamp = nrtime.EpochMilliseconds(time.Now())
		} else {
			deployment.Timestamp = nrtime.EpochMilliseconds(time.UnixMilli(deploymentTimestamp))
		}

		var flags []changetracking.ChangeTrackingValidationFlag
		for _, rawFlag := range deploymentValidationFlags {
			parts := strings.Split(rawFlag, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				switch part {
				case "ALLOW_CUSTOM_CATEGORY_OR_TYPE":
					flags = append(flags, changetracking.ChangeTrackingValidationFlagTypes.ALLOW_CUSTOM_CATEGORY_OR_TYPE)
				case "FAIL_ON_FIELD_LENGTH":
					flags = append(flags, changetracking.ChangeTrackingValidationFlagTypes.FAIL_ON_FIELD_LENGTH)
				case "FAIL_ON_REST_API_FAILURES":
					flags = append(flags, changetracking.ChangeTrackingValidationFlagTypes.FAIL_ON_REST_API_FAILURES)
				}
			}
		}

		dataHandlingRules := changetracking.ChangeTrackingDataHandlingRules{
			ValidationFlags: flags,
		}

		result, err := client.NRClient.ChangeTracking.ChangeTrackingCreateDeploymentWithContext(
			utils.SignalCtx,
			dataHandlingRules,
			deployment,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdChangeTrackingCreateDeployment)

	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentEntityGUID, "entityGuid", "", "the entity GUID of the entity being deployed (required)")
	utils.LogIfError(CmdChangeTrackingCreateDeployment.MarkFlagRequired("entityGuid"))

	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentVersion, "version", "", "the version of the deployed software, e.g. v1.1 (required)")
	utils.LogIfError(CmdChangeTrackingCreateDeployment.MarkFlagRequired("version"))

	CmdChangeTrackingCreateDeployment.Flags().StringSliceVar(&deploymentValidationFlags, "validationFlags", nil, "comma-separated list of validation flags, e.g. ALLOW_CUSTOM_CATEGORY_OR_TYPE,FAIL_ON_FIELD_LENGTH,FAIL_ON_REST_API_FAILURES (required)")
	utils.LogIfError(CmdChangeTrackingCreateDeployment.MarkFlagRequired("validationFlags"))

	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentChangelog, "changelog", "", "a URL to the changelog or a list of changes")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentCommit, "commit", "", "the commit identifier, e.g. a Git commit SHA")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentDeepLink, "deepLink", "", "a URL to the system that generated the deployment")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentType, "deploymentType", "", "the type of deployment, e.g. BASIC, BLUE_GREEN, CANARY, OTHER, ROLLING, SHADOW")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentDescription, "description", "", "a description of the deployment")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentGroupID, "groupId", "", "an identifier used to correlate account-wide changes across entities")
	CmdChangeTrackingCreateDeployment.Flags().Int64Var(&deploymentTimestamp, "timestamp", 0, "the start time of the deployment as milliseconds since the Unix epoch, defaults to now")
	CmdChangeTrackingCreateDeployment.Flags().StringVar(&deploymentUser, "user", "", "the username of the deployer or bot")
}
