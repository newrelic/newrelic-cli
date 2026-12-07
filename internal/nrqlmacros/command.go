package nrqlmacros

import (
	"github.com/spf13/cobra"
)

// Command represents the nrqlmacros command.
var Command = &cobra.Command{
	Use:   "nrqlmacros",
	Short: "Interact with New Relic nrqlmacros",
}
