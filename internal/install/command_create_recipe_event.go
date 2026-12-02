package install

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/installevents"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrtime"
)

var (
	recipeEventAccountID            int
	recipeEventCliVersion           string
	recipeEventComplete             bool
	recipeEventDisplayName          string
	recipeEventEntityGUID           string
	recipeEventErrorDetails         string
	recipeEventErrorMessage         string
	recipeEventErrorOptimizedMsg    string
	recipeEventHostName             string
	recipeEventInstallId            string
	recipeEventInstallLibVersion    string
	recipeEventKernelArch           string
	recipeEventKernelVersion        string
	recipeEventLogFilePath          string
	recipeEventName                 string
	recipeEventOs                   string
	recipeEventPlatform             string
	recipeEventPlatformFamily       string
	recipeEventPlatformVersion      string
	recipeEventRedirectURL          string
	recipeEventStatus               string
	recipeEventTargetedInstall      bool
	recipeEventTaskPath             string
	recipeEventTimestamp            int64
	recipeEventValidationDurationMs int64
)

var CmdCreateRecipeEvent = &cobra.Command{
	Use:     "create-recipe-event",
	Short:   "Create a new recipe installation event",
	Long:    "Create a new recipe installation event on behalf of the newrelic-cli for a given account.",
	Example: `newrelic install create-recipe-event --accountId 12345 --cliVersion 1.0.0 --displayName "Infrastructure Agent" --entityGuid MXxBUE18QVBQTElDQVRJT058MQ --hostName myhost --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --name infrastructure-agent --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --status INSTALLED --complete=true --targetedInstall=false --timestamp 1700000000 --validationDurationMilliseconds 5000`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		status := installevents.InstallationRecipeStatus{
			CliVersion:  recipeEventCliVersion,
			Complete:    recipeEventComplete,
			DisplayName: recipeEventDisplayName,
			EntityGUID:  common.EntityGUID(recipeEventEntityGUID),
			Error: installevents.InstallationStatusErrorInput{
				Details:          recipeEventErrorDetails,
				Message:          recipeEventErrorMessage,
				OptimizedMessage: recipeEventErrorOptimizedMsg,
			},
			HostName:                       recipeEventHostName,
			InstallId:                      recipeEventInstallId,
			InstallLibraryVersion:          recipeEventInstallLibVersion,
			KernelArch:                     recipeEventKernelArch,
			KernelVersion:                  recipeEventKernelVersion,
			LogFilePath:                    recipeEventLogFilePath,
			Name:                           recipeEventName,
			Os:                             recipeEventOs,
			Platform:                       recipeEventPlatform,
			PlatformFamily:                 recipeEventPlatformFamily,
			PlatformVersion:                recipeEventPlatformVersion,
			RedirectURL:                    recipeEventRedirectURL,
			Status:                         installevents.InstallationRecipeStatusType(recipeEventStatus),
			TargetedInstall:                recipeEventTargetedInstall,
			TaskPath:                       recipeEventTaskPath,
			ValidationDurationMilliseconds: recipeEventValidationDurationMs,
		}
		result, err := client.NRClient.InstallEvents.InstallationCreateRecipeEventWithContext(utils.SignalCtx, recipeEventAccountID, status)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateRecipeEvent)

	CmdCreateRecipeEvent.Flags().IntVar(&recipeEventAccountID, "accountId", 0, "the account ID for the recipe event")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("accountId"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventCliVersion, "cliVersion", "", "the version of the newrelic-cli used for the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("cliVersion"))

	CmdCreateRecipeEvent.Flags().BoolVar(&recipeEventComplete, "complete", false, "whether the recipe has been fully installed")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("complete"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventDisplayName, "displayName", "", "the display name for the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("displayName"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventEntityGUID, "entityGuid", "", "the entity GUID for the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("entityGuid"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventErrorDetails, "details", "", "error details for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventErrorMessage, "message", "", "error message for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventErrorOptimizedMsg, "optimizedMessage", "", "optimized error message for the recipe")

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventHostName, "hostName", "", "the host name of the machine")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("hostName"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventInstallId, "installId", "", "the unique ID for the install event")
	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventInstallLibVersion, "installLibraryVersion", "", "the version of the open-install-library being used")

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventKernelArch, "kernelArch", "", "the kernel architecture of the machine")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("kernelArch"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventKernelVersion, "kernelVersion", "", "the kernel version of the machine")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("kernelVersion"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventLogFilePath, "logFilePath", "", "the path to the log file on the host")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("logFilePath"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventName, "name", "", "the unique name for the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("name"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventOs, "os", "", "the OS of the machine")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("os"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventPlatform, "platform", "", "the platform name")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platform"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventPlatformFamily, "platformFamily", "", "the platform family name")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platformFamily"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventPlatformVersion, "platformVersion", "", "the platform version")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platformVersion"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventRedirectURL, "redirectUrl", "", "the redirect URL for the recipe")

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventStatus, "status", "", "the status for the recipe (e.g. INSTALLED, FAILED)")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("status"))

	CmdCreateRecipeEvent.Flags().BoolVar(&recipeEventTargetedInstall, "targetedInstall", false, "whether the recipe is a targeted install")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("targetedInstall"))

	CmdCreateRecipeEvent.Flags().StringVar(&recipeEventTaskPath, "taskPath", "", "the path to the installation task in the open-install-library")

	CmdCreateRecipeEvent.Flags().Int64Var(&recipeEventTimestamp, "timestamp", 0, "the Unix epoch seconds timestamp for the recipe event")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("timestamp"))

	CmdCreateRecipeEvent.Flags().Int64Var(&recipeEventValidationDurationMs, "validationDurationMilliseconds", 0, "the number of milliseconds it took to validate the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("validationDurationMilliseconds"))
}

func recipeEventTimestampToEpochSeconds() nrtime.EpochSeconds {
	return nrtime.EpochSeconds(time.Unix(recipeEventTimestamp, 0))
}
