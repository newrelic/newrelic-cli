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
	createDeploymentEntityGUID     string
	createDeploymentVersion        string
	createDeploymentValidationFlags []string
	createDeploymentChangelog      string
	createDeploymentCommit         string
	createDeploymentDeepLink       string
	createDeploymentDeploymentType string
	createDeploymentDescription    string
	createDeploymentGroupId        string
	createDeploymentTimestamp      int64
	createDeploymentUser           string
)

var CmdCreateDeployment = &cobra.Command{
	Use:   "createDeployment",
	Short: "Create a new deployment change tracking record",
	Long:  "Create a new deployment record in NRDB and its associated deployment marker.",
	Example: `newrelic changeTracking createDeployment --entityGuid <guid> --version v1.0.0 --validationFlags FAIL_ON_FIELD_LENGTH
  newrelic changeTracking createDeployment --entityGuid <guid> --version v1.2.3 --validationFlags FAIL_ON_FIELD_LENGTH --user deployer --commit abc1234`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		flags := make([]changetracking.ChangeTrackingValidationFlag, len(createDeploymentValidationFlags))
		for i, f := range createDeploymentValidationFlags {
			flags[i] = changetracking.ChangeTrackingValidationFlag(f)
		}

		rules := changetracking.ChangeTrackingDataHandlingRules{
			ValidationFlags: flags,
		}

		deployment := changetracking.ChangeTrackingDeploymentInput{
			EntityGUID:  common.EntityGUID(createDeploymentEntityGUID),
			Version:     createDeploymentVersion,
			Changelog:   createDeploymentChangelog,
			Commit:      createDeploymentCommit,
			DeepLink:    createDeploymentDeepLink,
			Description: createDeploymentDescription,
			GroupId:     createDeploymentGroupId,
			User:        createDeploymentUser,
		}

		if createDeploymentDeploymentType != "" {
			deployment.DeploymentType = changetracking.ChangeTrackingDeploymentType(createDeploymentDeploymentType)
		}

		if createDeploymentTimestamp != 0 {
			deployment.Timestamp = nrtime.EpochMilliseconds(time.UnixMilli(createDeploymentTimestamp))
		}

		_ = strings.TrimSpace("") // ensure strings import is used

		result, err := client.NRClient.ChangeTracking.ChangeTrackingCreateDeploymentWithContext(utils.SignalCtx, rules, deployment)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateDeployment)

	CmdCreateDeployment.Flags().StringVar(&createDeploymentEntityGUID, "entityGuid", "", "The entity GUID of the deployment target")
	utils.LogIfError(CmdCreateDeployment.MarkFlagRequired("entityGuid"))

	CmdCreateDeployment.Flags().StringVar(&createDeploymentVersion, "version", "", "The version of the deployed software")
	utils.LogIfError(CmdCreateDeployment.MarkFlagRequired("version"))

	CmdCreateDeployment.Flags().StringSliceVar(&createDeploymentValidationFlags, "validationFlags", []string{}, "Validation flags (e.g. FAIL_ON_FIELD_LENGTH)")
	utils.LogIfError(CmdCreateDeployment.MarkFlagRequired("validationFlags"))

	CmdCreateDeployment.Flags().StringVar(&createDeploymentChangelog, "changelog", "", "A URL to the changelog or list of changes")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentCommit, "commit", "", "The commit identifier (e.g. a Git commit SHA)")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentDeepLink, "deepLink", "", "A URL to the system that generated the deployment")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentDeploymentType, "deploymentType", "", "The type of deployment (e.g. BASIC, BLUE_GREEN, CANARY, ROLLING, SHADOW)")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentDescription, "description", "", "A description of the deployment")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentGroupId, "groupId", "", "An identifier to correlate account-wide changes across entities")
	CmdCreateDeployment.Flags().Int64Var(&createDeploymentTimestamp, "timestamp", 0, "The start time of the deployment in milliseconds since Unix epoch")
	CmdCreateDeployment.Flags().StringVar(&createDeploymentUser, "user", "", "The username of the deployer or bot")
}
