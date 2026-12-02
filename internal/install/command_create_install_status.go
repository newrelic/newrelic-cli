package install

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/installevents"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrtime"
)

var (
	installStatusAccountID         int
	installStatusCliVersion        string
	installStatusDeployedBy        string
	installStatusEnabledProxy      bool
	installStatusErrorDetails      string
	installStatusErrorMessage      string
	installStatusErrorOptimizedMsg string
	installStatusHostName          string
	installStatusInstallId         string
	installStatusInstallLibVersion string
	installStatusIsUnsupported     bool
	installStatusKernelArch        string
	installStatusKernelVersion     string
	installStatusLogFilePath       string
	installStatusOs                string
	installStatusPlatform          string
	installStatusPlatformFamily    string
	installStatusPlatformVersion   string
	installStatusRedirectURL       string
	installStatusState             string
	installStatusTargetedInstall   bool
	installStatusTimestamp         int64
)

var CmdCreateInstallStatus = &cobra.Command{
	Use:     "create-install-status",
	Short:   "Create a new installation status event",
	Long:    "Create a new installation status event on behalf of the newrelic-cli for a given account.",
	Example: `newrelic install create-install-status --accountId 12345 --cliVersion 1.0.0 --hostName myhost --installId abc123 --installLibraryVersion 2.0.0 --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --redirectUrl https://example.com --state COMPLETED --enabledProxy=false --isUnsupported=false --targetedInstall=false`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := installevents.InstallationInstallStatusInput{
			CliVersion:   installStatusCliVersion,
			DeployedBy:   installStatusDeployedBy,
			EnabledProxy: installStatusEnabledProxy,
			Error: installevents.InstallationStatusErrorInput{
				Details:          installStatusErrorDetails,
				Message:          installStatusErrorMessage,
				OptimizedMessage: installStatusErrorOptimizedMsg,
			},
			HostName:              installStatusHostName,
			InstallId:             installStatusInstallId,
			InstallLibraryVersion: installStatusInstallLibVersion,
			IsUnsupported:         installStatusIsUnsupported,
			KernelArch:            installStatusKernelArch,
			KernelVersion:         installStatusKernelVersion,
			LogFilePath:           installStatusLogFilePath,
			Os:                    installStatusOs,
			Platform:              installStatusPlatform,
			PlatformFamily:        installStatusPlatformFamily,
			PlatformVersion:       installStatusPlatformVersion,
			RedirectURL:           installStatusRedirectURL,
			State:                 installevents.InstallationInstallStateType(installStatusState),
			TargetedInstall:       installStatusTargetedInstall,
		}
		if installStatusTimestamp != 0 {
			input.Timestamp = nrtime.EpochSeconds(time.Unix(installStatusTimestamp, 0))
		}
		result, err := client.NRClient.InstallEvents.InstallationCreateInstallStatusWithContext(utils.SignalCtx, installStatusAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateInstallStatus)

	CmdCreateInstallStatus.Flags().IntVar(&installStatusAccountID, "accountId", 0, "the account ID for the installation status")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("accountId"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusCliVersion, "cliVersion", "", "the version of the newrelic-cli used for the installation")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("cliVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusDeployedBy, "deployedBy", "", "the source of the installation")

	CmdCreateInstallStatus.Flags().BoolVar(&installStatusEnabledProxy, "enabledProxy", false, "whether the installation is using a proxy")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("enabledProxy"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusErrorDetails, "details", "", "error details for the installation attempt")
	CmdCreateInstallStatus.Flags().StringVar(&installStatusErrorMessage, "message", "", "error message for the installation attempt")
	CmdCreateInstallStatus.Flags().StringVar(&installStatusErrorOptimizedMsg, "optimizedMessage", "", "optimized error message for the installation attempt")

	CmdCreateInstallStatus.Flags().StringVar(&installStatusHostName, "hostName", "", "the host name of the machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("hostName"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusInstallId, "installId", "", "the unique ID for the install status")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("installId"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusInstallLibVersion, "installLibraryVersion", "", "the version of the open-install-library being used")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("installLibraryVersion"))

	CmdCreateInstallStatus.Flags().BoolVar(&installStatusIsUnsupported, "isUnsupported", false, "whether the installation is unsupported on the host machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("isUnsupported"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusKernelArch, "kernelArch", "", "the kernel architecture of the machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("kernelArch"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusKernelVersion, "kernelVersion", "", "the kernel version of the machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("kernelVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusLogFilePath, "logFilePath", "", "the path to the log file on the host")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("logFilePath"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusOs, "os", "", "the OS of the machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("os"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusPlatform, "platform", "", "the platform name")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platform"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusPlatformFamily, "platformFamily", "", "the platform family name")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platformFamily"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusPlatformVersion, "platformVersion", "", "the platform version")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platformVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusRedirectURL, "redirectUrl", "", "the redirect URL for the installation")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("redirectUrl"))

	CmdCreateInstallStatus.Flags().StringVar(&installStatusState, "state", "", "the state of the installation (COMPLETED or STARTED)")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("state"))

	CmdCreateInstallStatus.Flags().BoolVar(&installStatusTargetedInstall, "targetedInstall", false, "whether the installation is a targeted install")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("targetedInstall"))

	CmdCreateInstallStatus.Flags().Int64Var(&installStatusTimestamp, "timestamp", 0, "the Unix epoch seconds timestamp for the install event")
}
