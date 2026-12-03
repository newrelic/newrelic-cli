package pipelinecontrol

import (
	"github.com/spf13/cobra"
)

// Command represents the pipelinecontrol command.
var Command = &cobra.Command{
	Use:   "pipelinecontrol",
	Short: "Interact with New Relic pipelinecontrol",
}
