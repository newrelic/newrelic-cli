package aimonitoring

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// The model settings step. Like the playground UI, it follows the selected model's own
// parameter definitions: models have different parameters, each with its own type, default
// and allowed range, so nothing is hard-coded here when the definitions are available.

const (
	playgroundParamsEachOption     = 0
	playgroundParamsDefaultsOption = 1
)

func paramLabel(p playgroundModelParameter) string {
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}

	return p.Key
}

func isBoolParam(p playgroundModelParameter) bool {
	return strings.Contains(strings.ToUpper(p.Type), "BOOL")
}

func isNumericParam(p playgroundModelParameter) bool {
	t := strings.ToUpper(p.Type)

	for _, token := range []string{"INT", "FLOAT", "NUMBER", "DOUBLE"} {
		if strings.Contains(t, token) {
			return true
		}
	}

	return false
}

func isIntParam(p playgroundModelParameter) bool {
	return strings.Contains(strings.ToUpper(p.Type), "INT")
}

func formatNumber(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// describeParamRange says what a parameter accepts, in words.
func describeParamRange(p playgroundModelParameter) string {
	switch {
	case len(p.AllowedValues) > 0:
		return "one of " + strings.Join(p.AllowedValues, ", ")
	case isBoolParam(p):
		return "true or false"
	case isNumericParam(p) && p.MinValue != nil && p.MaxValue != nil:
		return fmt.Sprintf("%s to %s", formatNumber(*p.MinValue), formatNumber(*p.MaxValue))
	case isNumericParam(p) && p.MinValue != nil:
		return "at least " + formatNumber(*p.MinValue)
	case isNumericParam(p) && p.MaxValue != nil:
		return "at most " + formatNumber(*p.MaxValue)
	case isNumericParam(p):
		return "a number"
	}

	return ""
}

// validateParamValue checks a typed value against the parameter's own definition.
func validateParamValue(p playgroundModelParameter, value string) error {
	value = strings.TrimSpace(value)

	if value == "" {
		if p.Required {
			return errors.New("a value is required")
		}

		return nil
	}

	if len(p.AllowedValues) > 0 {
		for _, a := range p.AllowedValues {
			if a == value {
				return nil
			}
		}

		return fmt.Errorf("must be one of %s", strings.Join(p.AllowedValues, ", "))
	}

	if isBoolParam(p) {
		if value != "true" && value != "false" {
			return errors.New("must be true or false")
		}

		return nil
	}

	if !isNumericParam(p) {
		return nil
	}

	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("must be a number (%s)", describeParamRange(p))
	}

	if isIntParam(p) && f != float64(int64(f)) {
		return errors.New("must be a whole number")
	}

	if (p.MinValue != nil && f < *p.MinValue) || (p.MaxValue != nil && f > *p.MaxValue) {
		return fmt.Errorf("must be %s", describeParamRange(p))
	}

	return nil
}

// askParameters sets v.modelParams for the model of v. With the model's parameter definitions each
// setting is shown with its default and its allowed range, and can be kept or edited. Without them
// (the API key cannot read the model list yet) the known values are shown and can be kept or edited,
// but their ranges cannot be checked.
func (w *playgroundWizard) askParameters(v *playgroundWizardVariant) error {
	if len(v.paramDefs) == 0 {
		return w.askKnownParameters(v)
	}

	w.say("\nSettings of %s: %d available. Each shows its default and the range it accepts.", v.modelID, len(v.paramDefs))

	choice, err := w.prompt.Select("Model settings", []string{"Go through each setting", "Use all the defaults"}, playgroundParamsEachOption)
	if err != nil {
		return err
	}

	params := []playgroundRunKV{}

	for _, p := range v.paramDefs {
		value, err := w.askParameter(p, choice == playgroundParamsDefaultsOption)
		if err != nil {
			return err
		}

		if value != "" {
			params = append(params, playgroundRunKV{Key: p.Key, Value: value})
		}
	}

	v.modelParams = params

	return nil
}

// askParameter returns the value to send for one parameter, or "" to leave it unset.
func (w *playgroundWizard) askParameter(p playgroundModelParameter, defaultsOnly bool) (string, error) {
	def := strings.TrimSpace(p.DefaultValue)
	rng := describeParamRange(p)

	if defaultsOnly && (def != "" || !p.Required) {
		return def, nil
	}

	head := fmt.Sprintf("\n%s (%s)", paramLabel(p), p.Key)
	if p.Required {
		head += " [required]"
	}

	w.say("%s", head)

	if strings.TrimSpace(p.Description) != "" {
		w.say("  %s", strings.TrimSpace(p.Description))
	}

	if rng != "" {
		w.say("  allowed: %s", rng)
	}

	editLabel := "Edit it"
	if rng != "" {
		editLabel = fmt.Sprintf("Edit it (%s)", rng)
	}

	keepLabel := "Leave it unset"
	if def != "" {
		keepLabel = fmt.Sprintf("Use the default (%s)", def)
	}

	// A required setting with no default has nothing to keep: it must be given.
	if !(p.Required && def == "") {
		choice, err := w.prompt.Select(paramLabel(p), []string{keepLabel, editLabel}, 0)
		if err != nil {
			return "", err
		}

		if choice == 0 {
			return def, nil
		}
	}

	return w.editParameter(p, def)
}

func (w *playgroundWizard) editParameter(p playgroundModelParameter, def string) (string, error) {
	label := paramLabel(p)

	if len(p.AllowedValues) > 0 || isBoolParam(p) {
		options := p.AllowedValues
		if len(options) == 0 {
			options = []string{"true", "false"}
		}

		start := 0

		for i, o := range options {
			if o == def {
				start = i
			}
		}

		if !p.Required {
			options = append(append([]string{}, options...), "Leave it unset")
		}

		idx, err := w.prompt.Select(label, options, start)
		if err != nil {
			return "", err
		}

		if !p.Required && idx == len(options)-1 {
			return "", nil
		}

		return options[idx], nil
	}

	message := label
	if rng := describeParamRange(p); rng != "" {
		message = fmt.Sprintf("%s (%s)", label, rng)
	}

	value, err := w.prompt.Input(message, def, func(s string) error { return validateParamValue(p, s) })
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(value), nil
}

// askKnownParameters is the step when the model's parameter definitions are not available.
func (w *playgroundWizard) askKnownParameters(v *playgroundWizardVariant) error {
	// Nothing is known about the model's settings. Like the playground UI, which only sends settings from the
	// model's own definition, none are made up: a guessed limit could be above what the model accepts.
	if len(v.modelParams) == 0 {
		return w.askNewParameters(v)
	}

	w.say("\nNote: the settings of this model and their ranges are not available to your API key yet, so the values below cannot be checked against a range.")

	shown := make([]string, len(v.modelParams))
	for i, p := range v.modelParams {
		shown[i] = fmt.Sprintf("%s = %s", p.Key, p.Value)
	}

	w.say("Model settings: %s", strings.Join(shown, ", "))

	choice, err := w.prompt.Select("Model settings", []string{"Use these values", "Edit them"}, 0)
	if err != nil {
		return err
	}

	if choice == 0 {
		return nil
	}

	edited := make([]playgroundRunKV, 0, len(v.modelParams))

	for _, p := range v.modelParams {
		value, err := w.prompt.Input(fmt.Sprintf("%s (now %s)", p.Key, p.Value), p.Value, func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("a value is required")
			}

			return nil
		})
		if err != nil {
			return err
		}

		edited = append(edited, playgroundRunKV{Key: p.Key, Value: strings.TrimSpace(value)})
	}

	v.modelParams = edited

	return nil
}

// askNewParameters is the step for a model whose settings are not known: by default none are sent and the
// provider's own defaults apply, and the user can add settings by name.
func (w *playgroundWizard) askNewParameters(v *playgroundWizardVariant) error {
	w.say("\nNote: the settings of this model are not available to your API key yet, and none are known from earlier runs, so the provider's own defaults are used.")

	choice, err := w.prompt.Select("Model settings", []string{"Use the provider's defaults (send no settings)", "Add settings"}, 0)
	if err != nil || choice == 0 {
		return err
	}

	params := []playgroundRunKV{}

	for {
		key, err := w.prompt.Input("Setting name (leave empty to finish)", "", nil)
		if err != nil {
			return err
		}

		key = strings.TrimSpace(key)
		if key == "" {
			break
		}

		value, err := w.prompt.Input("Value of "+key, "", func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("a value is required")
			}

			return nil
		})
		if err != nil {
			return err
		}

		params = append(params, playgroundRunKV{Key: key, Value: strings.TrimSpace(value)})
	}

	v.modelParams = params

	return nil
}
