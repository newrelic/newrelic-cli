package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The interactive run asks the user for everything a run needs, one question
// at a time, and builds the run input from the answers.

const (
	// Same limits and characters as the variant name field of the playground UI.
	playgroundVariantNameSuffixes = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	playgroundDatasetExampleFile = "playground-dataset.json"
	playgroundRunSaveFile        = "playground-run.json"
)

// playgroundVariantNameInvalid is VARIANT_LABEL_INVALID_CHARACTERS of the playground UI.
var playgroundVariantNameInvalid = regexp.MustCompile(`[@#$%/\\?,"]`)

var errPlaygroundWizardCancelled = errors.New("cancelled")

// playgroundPrompter asks the user questions. The terminal one is in playground_prompter.go.
type playgroundPrompter interface {
	Input(message, def string, validate func(string) error) (string, error)
	Select(message string, options []string, def int) (int, error)
	// MultiSelect returns the chosen positions. min and max limit how many may be chosen (0 means no limit).
	MultiSelect(message string, options []string, min, max int) ([]int, error)
	Confirm(message string, def bool) (bool, error)
	// Editor opens the user's editor on text; ext is the file extension, such as ".txt".
	Editor(message, text, ext string) (string, error)
}

type playgroundWizard struct {
	graph     playgroundGraphFunc
	accountID int
	prompt    playgroundPrompter
	out       io.Writer

	// datasets reads the datasets of the account for the dataset step.
	datasets playgroundDatasetSource

	// evaluators reads the managed and custom evaluators of the account for the evaluators step.
	evaluators playgroundEvaluatorAPI

	// nrql and userID let the wizard offer the models used in earlier runs when the
	// account's model list cannot be read. Both are optional.
	nrql   playgroundNRQLFunc
	userID int64
}

// playgroundWizardVariant is what is asked for one variant, kept so the next one can reuse it.
type playgroundWizardVariant struct {
	name         string
	provider     playgroundProvider
	modelID      string
	modelParams  []playgroundRunKV
	paramDefs    []playgroundModelParameter
	systemPrompt string
	userPrompt   string
}

// ---------------------------------------------------------------------------
// Rules
// ---------------------------------------------------------------------------

// nextPlaygroundVariantName is the name the playground UI gives a new variant: "Variant A", "Variant B", ...
func nextPlaygroundVariantName(used []string) string {
	taken := map[string]bool{}
	for _, u := range used {
		taken[strings.ToLower(u)] = true
	}

	for _, letter := range playgroundVariantNameSuffixes {
		if name := "Variant " + string(letter); !taken[strings.ToLower(name)] {
			return name
		}
	}

	return fmt.Sprintf("Variant %d", len(used)+1)
}

// validatePlaygroundVariantName applies the rules of the variant name field of the playground UI.
func validatePlaygroundVariantName(name string, used []string) error {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		return errors.New("variant name is required")
	case utf16Len(name) > playgroundMaxVariantLabelChars:
		return fmt.Errorf("maximum of %d characters", playgroundMaxVariantLabelChars)
	case playgroundVariantNameInvalid.MatchString(name):
		return errors.New(`avoid special characters such as @, #, $, %, /, \, ?, comma or quotes`)
	}

	for _, u := range used {
		if strings.EqualFold(u, name) {
			return errors.New("a variant with this name already exists")
		}
	}

	return nil
}

func previewPrompt(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > 50 {
		return string([]rune(s)[:50]) + "..."
	}

	return s
}

// ---------------------------------------------------------------------------
// The questions
// ---------------------------------------------------------------------------

func (w *playgroundWizard) say(format string, args ...interface{}) {
	fmt.Fprintf(w.out, format+"\n", args...)
}

// run asks all the questions and returns the run input.
func (w *playgroundWizard) run(ctx context.Context) (playgroundRunInput, error) {
	in := playgroundRunInput{}

	providers, typesKnown, err := w.loadProviders(ctx)
	if err != nil {
		return in, err
	}

	if len(providers) == 0 {
		return in, errors.New("the account has no model providers: add one in the playground first")
	}

	var prev *playgroundWizardVariant

	names := []string{}

	for {
		v, err := w.askVariant(ctx, providers, typesKnown, names, prev)
		if err != nil {
			return in, err
		}

		names = append(names, v.name)
		prev = &v

		in.Variations = append(in.Variations, playgroundRunVariation{
			VariationID: fmt.Sprintf("variant_%d", len(in.Variations)+1),
			LabelName:   v.name,
			ProviderID:  v.provider.ID,
			ModelID:     v.modelID,
			ModelParams: v.modelParams,
			Messages:    variantMessages(v),
		})

		if len(in.Variations) >= playgroundMaxVariants {
			w.say("\nThat is the most a run can have: %d variants.", playgroundMaxVariants)

			break
		}

		more, err := w.prompt.Confirm("Add another variant?", false)
		if err != nil {
			return in, err
		}

		if !more {
			break
		}
	}

	in.Dataset, in.Inputs, in.Variations, err = w.askDataset(in.Variations)
	if err != nil {
		return in, err
	}

	if in.Dataset == nil && len(in.Inputs) == 0 {
		in.Inputs, err = w.askInputs(in.Variations)
		if err != nil {
			return in, err
		}
	}

	in.Evaluators, err = w.askEvaluators(ctx)
	if err != nil {
		return in, err
	}

	return in, nil
}

func variantMessages(v playgroundWizardVariant) []playgroundRunMessage {
	msgs := []playgroundRunMessage{}

	if strings.TrimSpace(v.systemPrompt) != "" {
		msgs = append(msgs, playgroundRunMessage{Role: "SYSTEM", Content: v.systemPrompt})
	}

	return append(msgs, playgroundRunMessage{Role: "USER", Content: v.userPrompt})
}

// loadProviders reads the saved providers. typesKnown is false when the API key cannot read the
// provider type: the providers are still listed, but their models cannot be.
func (w *playgroundWizard) loadProviders(ctx context.Context) ([]playgroundProvider, bool, error) {
	providers, err := listPlaygroundProviders(ctx, w.graph, w.accountID)
	if err == nil {
		// A provider type the playground page hides (for example NERD_COMPLETION) is not offered here either.
		return selectPlaygroundProviders(providers, "", ""), true, nil
	}

	providers, namesErr := listPlaygroundProviderNames(ctx, w.graph, w.accountID)
	if namesErr != nil {
		return nil, false, namesErr
	}

	w.say("Note: your API key cannot read the type of a provider yet, so the model list is not available. You will type the model id.")

	return providers, false, nil
}

func (w *playgroundWizard) askVariant(ctx context.Context, providers []playgroundProvider, typesKnown bool, used []string, prev *playgroundWizardVariant) (playgroundWizardVariant, error) {
	var v playgroundWizardVariant

	n := len(used) + 1
	w.say("\n--- Variant %d ---", n)

	name, err := w.prompt.Input("Variant name", nextPlaygroundVariantName(used), func(s string) error {
		return validatePlaygroundVariantName(s, used)
	})
	if err != nil {
		return v, err
	}

	v.name = strings.TrimSpace(name)

	if prev != nil {
		label := fmt.Sprintf("Reuse the model of %q (%s, %s)", prev.name, prev.provider.Name, prev.modelID)

		choice, err := w.prompt.Select("Model", []string{label, "Choose a different provider and model"}, 0)
		if err != nil {
			return v, err
		}

		if choice == 0 {
			// The model is reused; its settings are asked again, starting from the previous values.
			v.provider, v.modelID, v.modelParams, v.paramDefs = prev.provider, prev.modelID, prev.modelParams, prev.paramDefs
		}
	}

	if v.modelID == "" {
		if err := w.askModel(ctx, &v, providers, typesKnown); err != nil {
			return v, err
		}
	}

	if err := w.askParameters(&v); err != nil {
		return v, err
	}

	if prev == nil {
		w.say("\nTip: to put a value into a prompt, write it as {{name}}, with two curly brackets on each side, for example {{customer_message}}.")
		w.say("A single pair, {name}, is plain text and is not filled in. With a dataset, the name is a column of the dataset.")
	}

	if v.systemPrompt, err = w.askPrompt("System prompt (optional, leave empty to skip)", "system prompt", prevSystem(prev), false); err != nil {
		return v, err
	}

	if v.userPrompt, err = w.askPrompt("User prompt", "user prompt", prevUser(prev), true); err != nil {
		return v, err
	}

	return v, nil
}

func prevSystem(p *playgroundWizardVariant) string {
	if p == nil {
		return ""
	}

	return p.systemPrompt
}

func prevUser(p *playgroundWizardVariant) string {
	if p == nil {
		return ""
	}

	return p.userPrompt
}

func (w *playgroundWizard) askModel(ctx context.Context, v *playgroundWizardVariant, providers []playgroundProvider, typesKnown bool) error {
	options := make([]string, len(providers))

	for i, p := range providers {
		options[i] = p.Name
		if p.Type != "" {
			options[i] = fmt.Sprintf("%s (%s)", p.Name, p.Type)
		}
	}

	idx, err := w.prompt.Select("Model provider", options, 0)
	if err != nil {
		return err
	}

	v.provider = providers[idx]

	if typesKnown && v.provider.Type != "" {
		models, err := listModelsForProviderType(ctx, w.graph, v.provider.Type)

		switch {
		case err != nil:
			w.say("Note: the models of %s could not be read (%v). You will type the model id.", v.provider.Type, err)
		case len(models) == 0:
			w.say("Note: no models were found for %s. You will type the model id.", v.provider.Type)
		default:
			labels := make([]string, len(models))
			for i, m := range models {
				labels[i] = m.ModelID
				if m.Name != "" && m.Name != m.ModelID {
					labels[i] = fmt.Sprintf("%s (%s)", m.ModelID, m.Name)
				}
			}

			mi, err := w.prompt.Select("Model", labels, 0)
			if err != nil {
				return err
			}

			v.modelID = models[mi].ModelID
			v.paramDefs = models[mi].Parameters

			return nil
		}
	}

	if past := w.pastModels(ctx, v.provider); len(past) > 0 {
		labels := make([]string, 0, len(past)+1)
		for _, m := range past {
			labels = append(labels, m.ModelID)
		}

		labels = append(labels, "Type a different model id")

		mi, err := w.prompt.Select(fmt.Sprintf("Model (used with %s before)", v.provider.Name), labels, 0)
		if err != nil {
			return err
		}

		if mi < len(past) {
			v.modelID = past[mi].ModelID
			v.modelParams = past[mi].Params

			return nil
		}
	}

	id, err := w.prompt.Input("Model id (for example gpt-4o)", "", func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New("model id is required")
		}

		return nil
	})
	if err != nil {
		return err
	}

	v.modelID = strings.TrimSpace(id)

	return nil
}

// pastModels lists the models used with the provider in earlier runs. The account's own model
// list is not available to this API key, so this is a shortcut, not the full list.
func (w *playgroundWizard) pastModels(ctx context.Context, provider playgroundProvider) []playgroundPastModel {
	if w.nrql == nil || w.userID == 0 {
		return nil
	}

	past, err := listPastModelsForProvider(ctx, w.nrql, w.userID, provider.ID)
	if err != nil {
		w.say("Note: the models of your earlier runs could not be read (%v).", err)

		return nil
	}

	if len(past) > 0 {
		w.say("Note: the full model list is not available to your API key yet. These are the models you used with %s in your recent runs.", provider.Name)
	}

	return past
}

// isFilePromptRequest tells "@file", "@file:PATH" and "@file PATH" from ordinary text.
func isFilePromptRequest(text string) bool {
	lower := strings.ToLower(text)

	return lower == "@file" || strings.HasPrefix(lower, "@file:") || strings.HasPrefix(lower, "@file ")
}

// promptFilePath returns the path written after "@file", or "" when there is none.
func promptFilePath(text string) string {
	rest := strings.TrimSpace(text[len("@file"):])

	return strings.TrimSpace(strings.TrimPrefix(rest, ":"))
}

// askPrompt asks for a prompt, offering to reuse the one of the previous variant. The prompt is typed
// on one line and finished with Enter. For a long or multi-line prompt, "@editor" opens the user's
// editor and "@file:PATH" reads the prompt from a file.
func (w *playgroundWizard) askPrompt(message, what, previous string, required bool) (string, error) {
	if strings.TrimSpace(previous) != "" {
		choice, err := w.prompt.Select(strings.ToUpper(what[:1])+what[1:],
			[]string{fmt.Sprintf("Reuse the previous %s: %q", what, previewPrompt(previous)), "Type a new one"}, 0)
		if err != nil {
			return "", err
		}

		if choice == 0 {
			return previous, nil
		}
	}

	hint := message + " (Enter to finish; @editor for a long prompt; @file:PATH to read a file)"

	for {
		typed, err := w.prompt.Input(hint, "", nil)
		if err != nil {
			return "", err
		}

		text := strings.TrimSpace(typed)

		switch {
		case strings.EqualFold(text, "@editor"):
			text, err = w.prompt.Editor(fmt.Sprintf("Write the %s. Save and close the editor when you are done.", what), "", ".txt")
			if err != nil {
				return "", err
			}

			text = strings.TrimSpace(text)
		case isFilePromptRequest(text):
			path := promptFilePath(text)

			// "@file" on its own: ask for the path.
			if path == "" {
				path, err = w.prompt.Input("File to read the "+what+" from", "", func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errors.New("a file path is required")
					}

					return nil
				})
				if err != nil {
					return "", err
				}

				path = strings.TrimSpace(path)
			}

			data, readErr := os.ReadFile(path)
			if readErr != nil {
				w.say("The file could not be read: %v", readErr)

				continue
			}

			text = strings.TrimSpace(string(data))
		}

		if text == "" && required {
			w.say("The %s cannot be empty.", what)

			continue
		}

		if utf16Len(text) > playgroundMaxBlockChars {
			w.say("The %s is longer than %d characters.", what, playgroundMaxBlockChars)

			continue
		}

		w.noteSingleBraces(text)

		return text, nil
	}
}

// singleBracePlaceholder matches {name} written with one pair of curly brackets, which is not a placeholder.
var singleBracePlaceholder = regexp.MustCompile(`(?:^|[^{])\{([A-Za-z_][\w-]*)\}(?:[^}]|$)`)

// noteSingleBraces says so when a prompt has {name} with one pair of curly brackets, which is sent as it is.
func (w *playgroundWizard) noteSingleBraces(text string) {
	if m := singleBracePlaceholder.FindStringSubmatch(text); m != nil {
		w.say("Note: {%s} has one pair of curly brackets, so it is sent as plain text. To fill in a value, write {{%s}}.", m[1], m[1])
	}
}

// ---------------------------------------------------------------------------
// Dataset, inputs and evaluators
// ---------------------------------------------------------------------------

type playgroundDatasetExample struct {
	DatasetEntityGuid    string   `json:"datasetEntityGuid" yaml:"datasetEntityGuid"`
	DatasetEntityVersion string   `json:"datasetEntityVersion,omitempty" yaml:"datasetEntityVersion,omitempty"`
	Rows                 []string `json:"rows" yaml:"rows"`
}

// playgroundDatasetExampleJSON is the example dataset file, with its values to be replaced marked by < >.
func playgroundDatasetExampleJSON() []byte {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // keep < and > readable in the example
	enc.SetIndent("", "  ")

	_ = enc.Encode(playgroundDatasetExample{
		DatasetEntityGuid:    "<the dataset's entity id>",
		DatasetEntityVersion: "<the id of the dataset's version>",
		Rows:                 []string{"<position of a row, 0 is the first>"},
	})

	return buf.Bytes()
}

func isPlaygroundPlaceholder(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "<") }

// checkPlaygroundDataset checks a dataset and returns every problem found, each as text for
// "<where>: <problem>". The dataset is nil when there are problems.
func checkPlaygroundDataset(ex playgroundDatasetExample) (*playgroundRunDataset, []string) {
	var problems []string

	guid := strings.TrimSpace(ex.DatasetEntityGuid)

	switch {
	case guid == "":
		problems = append(problems, "datasetEntityGuid is required")
	case isPlaygroundPlaceholder(guid):
		problems = append(problems, "datasetEntityGuid still has the example text: use the dataset's entity id (find it with: newrelic aimonitoring dataset search)")
	}

	version := strings.TrimSpace(ex.DatasetEntityVersion)

	switch {
	case version == "":
		problems = append(problems, "datasetEntityVersion is required: use the id of the dataset's version (find it with: newrelic aimonitoring dataset-version list)")
	case isPlaygroundPlaceholder(version):
		problems = append(problems, "datasetEntityVersion still has the example text: use the id of the dataset's version (find it with: newrelic aimonitoring dataset-version list)")
	}

	rows := []string{}
	seen := map[int]bool{}

	if len(ex.Rows) == 0 {
		problems = append(problems, "rows needs at least one row position")
	}

	if len(ex.Rows) > playgroundMaxDatasetRows {
		problems = append(problems, fmt.Sprintf("a run can use at most %d rows, the dataset lists %d", playgroundMaxDatasetRows, len(ex.Rows)))
	}

	for i, r := range ex.Rows {
		row := strings.TrimSpace(r)

		switch n, err := strconv.Atoi(row); {
		case row == "":
			problems = append(problems, fmt.Sprintf("rows[%d] is empty", i))
		case isPlaygroundPlaceholder(row):
			problems = append(problems, fmt.Sprintf("rows[%d] still has the example text: use the position of a row (0 is the first)", i))
		case err != nil || n < 0:
			problems = append(problems, fmt.Sprintf("rows[%d] %q is not a row position: use a whole number from 0 (0 is the first row of the version)", i, row))
		case seen[n]:
			problems = append(problems, fmt.Sprintf("rows[%d] repeats row %d", i, n))
		default:
			seen[n] = true

			rows = append(rows, strconv.Itoa(n))
		}
	}

	if len(problems) > 0 {
		return nil, problems
	}

	return &playgroundRunDataset{DatasetEntityGuid: guid, DatasetEntityVersion: version, Rows: rows}, nil
}

// readPlaygroundDatasetFile reads a dataset file and checks it. The second result lists everything that is wrong with it.
func readPlaygroundDatasetFile(path string) (*playgroundRunDataset, []string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []string{fmt.Sprintf("cannot be read: %v", err)}
	}

	var ex playgroundDatasetExample

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&ex); err != nil {
		return nil, []string{fmt.Sprintf("is not valid JSON for a dataset: %v", err)}
	}

	return checkPlaygroundDataset(ex)
}

// askInputs asks for the values of the {{placeholders}} the prompts use, when there is no dataset to give them.
// One set of values is one input: the prompts run once for it. A run can have up to 5 inputs, as in the playground
// page, so one variable can be given several values by adding inputs.
func (w *playgroundWizard) askInputs(variations []playgroundRunVariation) ([]playgroundRunInputRow, error) {
	used := promptVariableSet(variations)
	names := make([]string, 0, len(used))

	for n := range used {
		names = append(names, n)
	}

	if len(names) == 0 {
		return nil, nil
	}

	sort.Strings(names)
	w.say("\nYour prompts use placeholders. Enter a value for each one. Each set of values is one input, and the prompts run once for every input.")

	rows := []playgroundRunInputRow{}

	for k := 1; k <= playgroundMaxInputs; k++ {
		if k > 1 {
			w.say("\nInput %d", k)
		}

		row := playgroundRunInputRow{InputID: fmt.Sprintf("input_%d", k), Values: []playgroundRunVariable{}}

		for _, name := range names {
			val, err := w.prompt.Input(fmt.Sprintf("Value for {{%s}} (input %d)", name, k), "", func(s string) error {
				if strings.TrimSpace(s) == "" {
					return errors.New("a value is required")
				}

				return nil
			})
			if err != nil {
				return nil, err
			}

			row.Values = append(row.Values, playgroundRunVariable{Name: name, Value: val})
		}

		rows = append(rows, row)

		if k == playgroundMaxInputs {
			w.say("\nThat is the most a run can have: %d inputs.", playgroundMaxInputs)

			break
		}

		more, err := w.prompt.Confirm("Add another input (another set of values)?", false)
		if err != nil {
			return nil, err
		}

		if !more {
			break
		}
	}

	return rows, nil
}

func (w *playgroundWizard) askEvaluators(ctx context.Context) ([]string, error) {
	use, err := w.prompt.Confirm("Do you want to add evaluators?", false)
	if err != nil || !use {
		return nil, err
	}

	kind, err := w.prompt.Select("Which type of evaluators do you want to choose from?",
		[]string{"Managed (built-in)", "Custom (created in this account)", "Both"}, 0)
	if err != nil {
		return nil, err
	}

	wanted := map[string]bool{}

	if kind == 0 || kind == 2 {
		wanted[playgroundEvaluatorManaged] = true
	}

	if kind == 1 || kind == 2 {
		wanted[playgroundEvaluatorCustom] = true
	}

	all, err := listPlaygroundEvaluators(ctx, w.evaluators, w.accountID)
	if err != nil {
		return nil, err
	}

	// Only the chosen types are offered. An evaluator the playground UI greys out as
	// "coming soon", or a custom one whose judge model is deprecated, cannot be used.
	usable := []playgroundEvaluator{}

	for _, e := range all {
		if wanted[e.Type] && e.Status != playgroundEvaluatorComingSoon && e.Status != playgroundEvaluatorDeprecated {
			usable = append(usable, e)
		}
	}

	if len(usable) == 0 {
		w.say("The account has no evaluators of the chosen type.")

		return nil, nil
	}

	labels := make([]string, len(usable))
	for i, e := range usable {
		labels[i] = e.Name
		if len(wanted) > 1 {
			labels[i] = fmt.Sprintf("%s (%s)", e.Name, e.Type)
		}
	}

	picked, err := w.prompt.MultiSelect("Evaluators (space to select, Enter to confirm)", labels, 0, 0)
	if err != nil {
		return nil, err
	}

	if len(picked) == 0 {
		w.say("No evaluator selected: continuing without evaluators. (Press Space on an evaluator to select it, then Enter.)")
	}

	ids := []string{}
	for _, i := range picked {
		ids = append(ids, usable[i].ID)
	}

	return ids, nil
}

// review shows the run and asks what to do with it: start it, save it to a file, edit it or cancel.
// It returns the run to start. Saving and editing come back to the same question.
func (w *playgroundWizard) review(in playgroundRunInput) (playgroundRunInput, error) {
	for {
		in = normalizePlaygroundRunInput(in)

		text, err := marshalPlaygroundConfig(in)
		if err != nil {
			return in, fmt.Errorf("failed to show the run: %w", err)
		}

		w.say("%s\n%s", playgroundRunSummary(in), text)

		choice, err := w.prompt.Select("This is your run. What do you want to do?",
			[]string{"Run it", "Save it to a file", "Edit it", "Cancel"}, 0)
		if err != nil {
			return in, err
		}

		switch choice {
		case 0:
			if err := validatePlaygroundRunInput(in); err != nil {
				w.say("The run cannot start: %v", err)

				continue
			}

			return in, nil
		case 1:
			path, err := w.prompt.Input("File to save the run to", playgroundRunSaveFile, func(s string) error {
				if strings.TrimSpace(s) == "" {
					return errors.New("a file name is required")
				}

				return nil
			})
			if err != nil {
				return in, err
			}

			path = strings.TrimSpace(path)

			if err := writePlaygroundConfigFile(path, in); err != nil {
				w.say("%v", err)

				continue
			}

			w.say("Saved to %s. Start it later with: newrelic aimonitoring playground run --file %s", path, path)
		case 2:
			edited, err := w.prompt.Editor("Edit the run (JSON). Save and close the editor when you are done.", string(text), ".json")
			if err != nil {
				return in, err
			}

			parsed, err := parsePlaygroundRunFile([]byte(edited))
			if err != nil {
				w.say("The edit was not used: %v", err)

				continue
			}

			parsed = normalizePlaygroundRunInput(parsed)
			if err := validatePlaygroundRunInput(parsed); err != nil {
				w.say("The edit was not used: %v", err)

				continue
			}

			in = parsed
		default:
			return in, errPlaygroundWizardCancelled
		}
	}
}

// playgroundRunSummary describes the run so the user can check it before it starts.
func playgroundRunSummary(in playgroundRunInput) string {
	var b strings.Builder

	b.WriteString("\n--- Run summary ---\n")

	for _, v := range in.Variations {
		fmt.Fprintf(&b, "  %s: model %s\n", v.LabelName, v.ModelID)
	}

	switch {
	case in.Dataset != nil:
		fmt.Fprintf(&b, "  dataset: %s (%d rows)\n", in.Dataset.DatasetEntityGuid, len(in.Dataset.Rows))
	case len(in.Inputs) > 0:
		fmt.Fprintf(&b, "  inputs: %d\n", len(in.Inputs))
	}

	fmt.Fprintf(&b, "  evaluators: %d\n", len(in.Evaluators))

	return b.String()
}
