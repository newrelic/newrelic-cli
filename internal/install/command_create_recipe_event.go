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
	creAccountID             int
	creCliVersion            string
	creComplete              bool
	creDisplayName           string
	creEntityGUID            string
	creErrorDetails          string
	creErrorMessage          string
	creErrorOptimizedMessage string
	creHostName              string
	creInstallId             string
	creInstallLibraryVersion string
	creKernelArch            string
	creKernelVersion         string
	creLogFilePath           string
	creName                  string
	creOs                    string
	crePlatform              string
	crePlatformFamily        string
	crePlatformVersion       string
	creRedirectURL           string
	creStatus                string
	creTargetedInstall       bool
	creTaskPath              string
	creValidationDurationMs  int64
)

var CmdCreateRecipeEvent = &cobra.Command{
	Use:   "create-recipe-event",
	Short: "Create a new recipe installation event",
	Long:  "Create a new recipe installation event on behalf of the newrelic-cli whenever the CLI attempts to install a recipe such as the infrastructure-agent.",
	Example: `newrelic install create-recipe-event --accountId 12345 --cliVersion 1.0.0 --displayName "Infrastructure Agent" --entityGuid MXxBUE18QVBQTElDQVRJT058MQ --hostName myhost --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --name infrastructure-agent --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --status INSTALLED --validationDurationMilliseconds 5000
newrelic install create-recipe-event --accountId 12345 --cliVersion 1.0.0 --displayName "Infrastructure Agent" --entityGuid MXxBUE18QVBQTElDQVRJT058MQ --hostName myhost --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --name infrastructure-agent --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --status FAILED --validationDurationMilliseconds 0 --complete=false`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		status := installevents.InstallationRecipeStatus{
			CliVersion:  creCliVersion,
			Complete:    creComplete,
			DisplayName: creDisplayName,
			EntityGUID:  common.EntityGUID(creEntityGUID),
			Error: installevents.InstallationStatusErrorInput{
				Details:          creErrorDetails,
				Message:          creErrorMessage,
				OptimizedMessage: creErrorOptimizedMessage,
			},
			HostName:                       creHostName,
			InstallId:                      creInstallId,
			InstallLibraryVersion:          creInstallLibraryVersion,
			KernelArch:                     creKernelArch,
			KernelVersion:                  creKernelVersion,
			LogFilePath:                    creLogFilePath,
			Name:                           creName,
			Os:                             creOs,
			Platform:                       crePlatform,
			PlatformFamily:                 crePlatformFamily,
			PlatformVersion:                crePlatformVersion,
			RedirectURL:                    creRedirectURL,
			Status:                         installevents.InstallationRecipeStatusType(creStatus),
			TargetedInstall:                creTargetedInstall,
			TaskPath:                       creTaskPath,
			ValidationDurationMilliseconds: creValidationDurationMs,
		}
		_ = time.Unix // ensure time import is used
		result, err := client.NRClient.InstallEvents.InstallationCreateRecipeEventWithContext(utils.SignalCtx, creAccountID, status)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateRecipeEvent)
	CmdCreateRecipeEvent.Flags().IntVar(&creAccountID, "accountId", 0, "the account ID for the recipe event")
	CmdCreateRecipeEvent.Flags().StringVar(&creCliVersion, "cliVersion", "", "the version of the newrelic-cli used for the recipe")
	CmdCreateRecipeEvent.Flags().BoolVar(&creComplete, "complete", false, "whether the recipe has been installed and all steps completed")
	CmdCreateRecipeEvent.Flags().StringVar(&creDisplayName, "displayName", "", "the display name for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creEntityGUID, "entityGuid", "", "the entity GUID for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creErrorDetails, "errorDetails", "", "error details for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creErrorMessage, "errorMessage", "", "error message for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creErrorOptimizedMessage, "errorOptimizedMessage", "", "optimized error message for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creHostName, "hostName", "", "the host name of the customer's machine")
	CmdCreateRecipeEvent.Flags().StringVar(&creInstallId, "installId", "", "the unique ID for the install event")
	CmdCreateRecipeEvent.Flags().StringVar(&creInstallLibraryVersion, "installLibraryVersion", "", "the version of the open-install-library being used")
	CmdCreateRecipeEvent.Flags().StringVar(&creKernelArch, "kernelArch", "", "the kernel architecture of the customer's machine")
	CmdCreateRecipeEvent.Flags().StringVar(&creKernelVersion, "kernelVersion", "", "the kernel version of the customer's machine")
	CmdCreateRecipeEvent.Flags().StringVar(&creLogFilePath, "logFilePath", "", "the path to the log file on the customer's host")
	CmdCreateRecipeEvent.Flags().StringVar(&creName, "name", "", "the unique name for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creOs, "os", "", "the OS of the customer's machine")
	CmdCreateRecipeEvent.Flags().StringVar(&crePlatform, "platform", "", "the platform name")
	CmdCreateRecipeEvent.Flags().StringVar(&crePlatformFamily, "platformFamily", "", "the platform family name")
	CmdCreateRecipeEvent.Flags().StringVar(&crePlatformVersion, "platformVersion", "", "the platform version")
	CmdCreateRecipeEvent.Flags().StringVar(&creRedirectURL, "redirectUrl", "", "the redirect URL for the recipe")
	CmdCreateRecipeEvent.Flags().StringVar(&creStatus, "status", "", "the status for the recipe (e.g. INSTALLED, FAILED, AVAILABLE)")
	CmdCreateRecipeEvent.Flags().BoolVar(&creTargetedInstall, "targetedInstall", false, "whether the recipe is a targeted install")
	CmdCreateRecipeEvent.Flags().StringVar(&creTaskPath, "taskPath", "", "the path to the installation task in the open-install-library")
	CmdCreateRecipeEvent.Flags().Int64Var(&creValidationDurationMs, "validationDurationMilliseconds", 0, "the number of milliseconds it took to validate the recipe")
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("cliVersion"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("complete"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("displayName"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("entityGuid"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("hostName"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("kernelArch"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("kernelVersion"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("logFilePath"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("os"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platform"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platformFamily"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("platformVersion"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateRecipeEvent.MarkFlagRequired("validationDurationMilliseconds"))
}

func init_nrtime_recipe() {
	_ = nrtime.EpochSeconds(time.Unix(0, 0))
}
