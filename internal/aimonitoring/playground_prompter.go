package aimonitoring

import (
	"errors"

	survey "github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
)

// terminalPrompter asks the questions in the terminal.
type terminalPrompter struct{}

// answer turns Ctrl-C into errPlaygroundWizardCancelled.
func answer(err error) error {
	if errors.Is(err, terminal.InterruptErr) {
		return errPlaygroundWizardCancelled
	}

	return err
}

func (terminalPrompter) Input(message, def string, validate func(string) error) (string, error) {
	var out string

	opts := []survey.AskOpt{}
	if validate != nil {
		opts = append(opts, survey.WithValidator(func(ans interface{}) error {
			s, _ := ans.(string)

			return validate(s)
		}))
	}

	err := survey.AskOne(&survey.Input{Message: message, Default: def}, &out, opts...)

	return out, answer(err)
}

func (terminalPrompter) Select(message string, options []string, def int) (int, error) {
	var idx int

	err := survey.AskOne(&survey.Select{Message: message, Options: options, Default: def}, &idx)

	return idx, answer(err)
}

func (terminalPrompter) MultiSelect(message string, options []string, min, max int) ([]int, error) {
	var picked []int

	opts := []survey.AskOpt{}
	if min > 0 {
		opts = append(opts, survey.WithValidator(survey.MinItems(min)))
	}

	if max > 0 {
		opts = append(opts, survey.WithValidator(survey.MaxItems(max)))
	}

	err := survey.AskOne(&survey.MultiSelect{Message: message, Options: options}, &picked, opts...)

	return picked, answer(err)
}

func (terminalPrompter) Confirm(message string, def bool) (bool, error) {
	var out bool

	err := survey.AskOne(&survey.Confirm{Message: message, Default: def}, &out)

	return out, answer(err)
}

func (terminalPrompter) Editor(message, text, ext string) (string, error) {
	var out string

	err := survey.AskOne(&survey.Editor{Message: message, Default: text, HideDefault: true, AppendDefault: true, FileName: "*" + ext}, &out)

	return out, answer(err)
}
