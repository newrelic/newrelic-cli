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
	cisAccountID             int
	cisCliVersion            string
	cisDeployedBy            string
	cisEnabledProxy          bool
	cisErrorDetails          string
	cisErrorMessage          string
	cisErrorOptimizedMessage string
	cisHostName              string
	cisInstallId             string
	cisInstallLibraryVersion string
	cisIsUnsupported         bool
	cisKernelArch            string
	cisKernelVersion         string
	cisLogFilePath           string
	cisOs                    string
	cisPlatform              string
	cisPlatformFamily        string
	cisPlatformVersion       string
	cisRedirectURL           string
	cisState                 string
	cisTargetedInstall       bool
	cisTimestamp             int64
)

var CmdCreateInstallStatus = &cobra.Command{
	Use:   "create-install-status",
	Short: "Create a new installation status event",
	Long:  "Create a new installation status event on behalf of the newrelic-cli whenever the CLI has started or completed an installation.",
	Example: `newrelic install create-install-status --accountId 12345 --cliVersion 1.0.0 --hostName myhost --installId abc123 --installLibraryVersion 2.0.0 --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --redirectUrl https://example.com --state COMPLETED
newrelic install create-install-status --accountId 12345 --cliVersion 1.0.0 --hostName myhost --installId abc123 --installLibraryVersion 2.0.0 --kernelArch x86_64 --kernelVersion 5.4.0 --logFilePath /tmp/nr.log --os linux --platform ubuntu --platformFamily debian --platformVersion 20.04 --redirectUrl https://example.com --state STARTED --enabledProxy --targetedInstall`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := installevents.InstallationInstallStatusInput{
			CliVersion:   cisCliVersion,
			DeployedBy:   cisDeployedBy,
			EnabledProxy: cisEnabledProxy,
			Error: installevents.InstallationStatusErrorInput{
				Details:          cisErrorDetails,
				Message:          cisErrorMessage,
				OptimizedMessage: cisErrorOptimizedMessage,
			},
			HostName:              cisHostName,
			InstallId:             cisInstallId,
			InstallLibraryVersion: cisInstallLibraryVersion,
			IsUnsupported:         cisIsUnsupported,
			KernelArch:            cisKernelArch,
			KernelVersion:         cisKernelVersion,
			LogFilePath:           cisLogFilePath,
			Os:                    cisOs,
			Platform:              cisPlatform,
			PlatformFamily:        cisPlatformFamily,
			PlatformVersion:       cisPlatformVersion,
			RedirectURL:           cisRedirectURL,
			State:                 installevents.InstallationInstallStateType(cisState),
			TargetedInstall:       cisTargetedInstall,
		}
		if cisTimestamp != 0 {
			input.Timestamp = nrtime.EpochSeconds(time.Unix(cisTimestamp, 0))
		}
		result, err := client.NRClient.InstallEvents.InstallationCreateInstallStatusWithContext(utils.SignalCtx, cisAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateInstallStatus)

	CmdCreateInstallStatus.Flags().IntVar(&cisAccountID, "accountId", 0, "the account ID for the installation status")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("accountId"))

	CmdCreateInstallStatus.Flags().StringVar(&cisCliVersion, "cliVersion", "", "the version of the newrelic-cli used for the installation")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("cliVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&cisDeployedBy, "deployedBy", "", "the source of the installation")

	CmdCreateInstallStatus.Flags().BoolVar(&cisEnabledProxy, "enabledProxy", false, "whether the installation is using a proxy")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("enabledProxy"))

	CmdCreateInstallStatus.Flags().StringVar(&cisErrorDetails, "details", "", "error details for the installation attempt")
	CmdCreateInstallStatus.Flags().StringVar(&cisErrorMessage, "message", "", "error message for the installation attempt")
	CmdCreateInstallStatus.Flags().StringVar(&cisErrorOptimizedMessage, "optimizedMessage", "", "optimized error message for the installation attempt")

	CmdCreateInstallStatus.Flags().StringVar(&cisHostName, "hostName", "", "the host name of the customer's machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("hostName"))

	CmdCreateInstallStatus.Flags().StringVar(&cisInstallId, "installId", "", "the unique ID for the install status")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("installId"))

	CmdCreateInstallStatus.Flags().StringVar(&cisInstallLibraryVersion, "installLibraryVersion", "", "the version of the open-install-library being used")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("installLibraryVersion"))

	CmdCreateInstallStatus.Flags().BoolVar(&cisIsUnsupported, "isUnsupported", false, "whether the installation is unsupported on the host machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("isUnsupported"))

	CmdCreateInstallStatus.Flags().StringVar(&cisKernelArch, "kernelArch", "", "the kernel architecture of the customer's machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("kernelArch"))

	CmdCreateInstallStatus.Flags().StringVar(&cisKernelVersion, "kernelVersion", "", "the kernel version of the customer's machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("kernelVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&cisLogFilePath, "logFilePath", "", "the path to the log file on the customer's host")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("logFilePath"))

	CmdCreateInstallStatus.Flags().StringVar(&cisOs, "os", "", "the OS of the customer's machine")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("os"))

	CmdCreateInstallStatus.Flags().StringVar(&cisPlatform, "platform", "", "the platform name")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platform"))

	CmdCreateInstallStatus.Flags().StringVar(&cisPlatformFamily, "platformFamily", "", "the platform family name")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platformFamily"))

	CmdCreateInstallStatus.Flags().StringVar(&cisPlatformVersion, "platformVersion", "", "the platform version")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("platformVersion"))

	CmdCreateInstallStatus.Flags().StringVar(&cisRedirectURL, "redirectUrl", "", "the redirect URL for the installation")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("redirectUrl"))

	CmdCreateInstallStatus.Flags().StringVar(&cisState, "state", "", "the state of the installation (COMPLETED or STARTED)")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("state"))

	CmdCreateInstallStatus.Flags().BoolVar(&cisTargetedInstall, "targetedInstall", false, "whether the installation is a targeted install")
	utils.LogIfError(CmdCreateInstallStatus.MarkFlagRequired("targetedInstall"))

	CmdCreateInstallStatus.Flags().Int64Var(&cisTimestamp, "timestamp", 0, "the timestamp (epoch seconds) for when the install event occurred")
}
