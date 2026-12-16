package aimonitoring

import (
	"errors"
	"fmt"
	"strings"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"

	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
)

var promptConfirm = func(msg string) (bool, error) {
	confirmed := false
	err := survey.AskOne(&survey.Confirm{Message: msg, Default: false}, &confirmed)
	return confirmed, err
}

func confirmAction(assumeYes bool, msg string) (bool, error) {
	if assumeYes {
		return true, nil
	}

	confirmed, err := promptConfirm(msg)
	if errors.Is(err, terminal.InterruptErr) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("confirmation required: re-run with --yes to skip this prompt: %w", err)
	}

	return confirmed, nil
}

// NerdGraph hides AI Monitoring dataset fields and types from accounts the feature is not
// enabled for, so these schema validation errors mean "not enabled", not a CLI bug.
var notEnabledMarkers = []string{`Cannot query field "aim`, `Unknown type "EntityManagementAim`}

// apiError wraps err with msg, replacing NerdGraph's schema errors with an explanation
// when the dataset feature is not enabled for the active account.
func apiError(msg string, err error) error {
	for _, m := range notEnabledMarkers {
		if strings.Contains(err.Error(), m) {
			return fmt.Errorf("%s: AI Monitoring datasets are not enabled for account %d. "+
				"To request access, log in to the New Relic UI and complete the opt-in, then contact New Relic support at https://support.newrelic.com/s/", msg, configAPI.GetActiveProfileAccountID())
		}
	}

	return fmt.Errorf("%s: %w", msg, err)
}
