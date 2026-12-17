package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

// The run config is the file a user writes for "playground run". It names
// things the way a person does (a saved provider by its name, an evaluator by
// its name) and the CLI turns it into the run input the service takes.

const playgroundRunConfigVersion = 1

type playgroundRunConfig struct {
	SchemaVersion *int                      `json:"schemaVersion" yaml:"schemaVersion"`
	Variants      []playgroundConfigVariant `json:"variants" yaml:"variants"`
	Inputs        []playgroundConfigInput   `json:"inputs" yaml:"inputs"`
	Evaluators    []string                  `json:"evaluators" yaml:"evaluators"`

	// Dataset is the dataset, written in the config. DatasetFile is the path of a dataset file
	// instead (see "run --dataset-json"). An empty path means no dataset.
	Dataset     *playgroundDatasetExample `json:"dataset,omitempty" yaml:"dataset,omitempty"`
	DatasetFile string                    `json:"datasetFile" yaml:"datasetFile"`
}

type playgroundConfigVariant struct {
	Label    string                    `json:"label" yaml:"label"`
	Model    playgroundConfigModel     `json:"model" yaml:"model"`
	Params   map[string]interface{}    `json:"params" yaml:"params"`
	Messages []playgroundConfigMessage `json:"messages" yaml:"messages"`
}

type playgroundConfigModel struct {
	Provider string `json:"provider" yaml:"provider"`
	ID       string `json:"id" yaml:"id"`
}

type playgroundConfigMessage struct {
	Role    string `json:"role" yaml:"role"`
	Content string `json:"content" yaml:"content"`
}

type playgroundConfigInput struct {
	Values         map[string]string `json:"values" yaml:"values"`
	ExpectedOutput string            `json:"expectedOutput" yaml:"expectedOutput"`
	Context        string            `json:"context" yaml:"context"`
}

// playgroundRunConfigExample is what "run --example" prints and "run --json" saves.
// datasetFile is the path of a dataset file ("run --dataset-json" writes one); empty means no dataset.
const playgroundRunConfigExample = `{
  "schemaVersion": 1,
  "variants": [
    {
      "label": "Billing, strict",
      "model": { "provider": "my-openai", "id": "gpt-4o" },
      "params": { "temperature": 0.2, "maxCompletionTokens": 1024 },
      "messages": [
        { "role": "system", "content": "You are the billing support assistant. Be polite and concise." },
        { "role": "user", "content": "Customer: {{prompt}}\nPolicy: {{context}}" }
      ]
    }
  ],
  "inputs": [
    {
      "values": { "prompt": "I was double-billed on invoice #9021.", "context": "Duplicate transactions are refundable." },
      "expectedOutput": "REFUND_APPROVED"
    }
  ],
  "evaluators": ["TOXICITY", "my-custom-evaluator"],
  "datasetFile": ""
}
`

// playgroundConfigProblem is one thing that is wrong in the config, with where it is.
type playgroundConfigProblem struct {
	Path string
	Text string
}

// playgroundConfigError lists every problem found in a config.
type playgroundConfigError struct {
	File     string
	Problems []playgroundConfigProblem
}

func (e *playgroundConfigError) Error() string {
	var b strings.Builder

	n := len(e.Problems)
	word := "problems"
	if n == 1 {
		word = "problem"
	}

	fmt.Fprintf(&b, "the run config has %d %s (%s):\n", n, word, e.File)

	for _, p := range e.Problems {
		if p.Path != "" {
			fmt.Fprintf(&b, "  %s: %s\n", p.Path, p.Text)
		} else {
			fmt.Fprintf(&b, "  %s\n", p.Text)
		}
	}

	b.WriteString("\nSee a correct example with: newrelic aimonitoring playground run --example\n")

	return b.String()
}

// isPlaygroundRunConfig tells a run config (it has "schemaVersion") from a plain run input.
func isPlaygroundRunConfig(data []byte) bool {
	var probe struct {
		SchemaVersion *int `json:"schemaVersion" yaml:"schemaVersion"`
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return false
	}

	if trimmed[0] == '{' {
		return json.Unmarshal(trimmed, &probe) == nil && probe.SchemaVersion != nil
	}

	return yaml.Unmarshal(trimmed, &probe) == nil && probe.SchemaVersion != nil
}

func parsePlaygroundRunConfig(data []byte) (playgroundRunConfig, error) {
	var cfg playgroundRunConfig

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.DisallowUnknownFields()

		if err := dec.Decode(&cfg); err != nil {
			return cfg, fmt.Errorf("the run config is not valid: %w", err)
		}

		return cfg, nil
	}

	if err := yaml.UnmarshalStrict(trimmed, &cfg); err != nil {
		return cfg, fmt.Errorf("the run config is not valid: %w", err)
	}

	return cfg, nil
}

// ---------------------------------------------------------------------------
// Checking
// ---------------------------------------------------------------------------

// closest returns the candidate nearest to the wanted text, when one is near enough to be a typo.
func closest(want string, candidates []string) string {
	best, bestDist := "", 1<<30

	w := strings.ToLower(strings.TrimSpace(want))
	for _, c := range candidates {
		d := editDistance(w, strings.ToLower(c))
		if d < bestDist {
			best, bestDist = c, d
		}
	}

	limit := len(w) / 3
	if limit < 2 {
		limit = 2
	}

	if bestDist <= limit {
		return best
	}

	return ""
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)

	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i

		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}

			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}

		prev = cur
	}

	return prev[len(rb)]
}

// nearest returns up to n distinct candidates, the most like the wanted text first.
func nearest(want string, candidates []string, n int) []string {
	w := strings.ToLower(strings.TrimSpace(want))
	seen := map[string]bool{}
	list := []string{}

	for _, c := range candidates {
		if !seen[c] {
			seen[c] = true
			list = append(list, c)
		}
	}

	sort.SliceStable(list, func(i, j int) bool {
		return editDistance(w, strings.ToLower(list[i])) < editDistance(w, strings.ToLower(list[j]))
	})

	if len(list) > n {
		list = list[:n]
	}

	return list
}

// providerHint names the saved providers in a message: all of them when there are few, otherwise the closest ones.
func providerHint(want string, names []string) string {
	const shown = 5

	distinct := nearest(want, names, len(names))
	if len(distinct) <= shown {
		return "Your providers: " + quotedList(distinct)
	}

	return fmt.Sprintf("You have %d providers, the closest are: %s", len(distinct), quotedList(distinct[:shown]))
}

func quotedList(items []string) string {
	if len(items) == 0 {
		return "none"
	}

	q := make([]string, len(items))
	for i, s := range items {
		q[i] = strconv.Quote(s)
	}

	return strings.Join(q, ", ")
}

// paramString writes a parameter value the way the service takes it: as text.
func paramString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case string:
		return strings.TrimSpace(t)
	default:
		return fmt.Sprint(t)
	}
}

// isScalarParam tells a number, text or true/false from a list or a nested object, which a setting cannot be.
func isScalarParam(v interface{}) bool {
	switch v.(type) {
	case map[string]interface{}, map[interface{}]interface{}, []interface{}:
		return false
	}

	return true
}

// resolveEvaluator finds an evaluator by id or by name. It returns the id to send,
// or a problem text when there is no single match.
func resolveEvaluator(want string, all []playgroundEvaluator) (string, string) {
	w := strings.TrimSpace(want)
	if w == "" {
		return "", "is empty"
	}

	var hits []playgroundEvaluator

	for _, e := range all {
		if strings.EqualFold(e.ID, w) || strings.EqualFold(e.Name, w) {
			hits = append(hits, e)
		}
	}

	switch len(hits) {
	case 1:
		// The playground page greys these out: it does not show their scores yet.
		if hits[0].Status == playgroundEvaluatorComingSoon {
			return "", fmt.Sprintf("evaluator %q is coming soon: the playground does not show its scores yet", want)
		}

		if hits[0].Status == playgroundEvaluatorDeprecated {
			return "", fmt.Sprintf("evaluator %q is deprecated: the model it uses is no longer available", want)
		}

		return hits[0].ID, ""
	case 0:
		names := make([]string, 0, len(all))
		for _, e := range all {
			names = append(names, e.Name)
		}

		text := fmt.Sprintf("evaluator %q not found.", want)
		if c := closest(w, names); c != "" {
			text += fmt.Sprintf(" Did you mean %q?", c)
		}

		return "", text + " List them with: newrelic aimonitoring playground evaluators"
	default:
		ids := make([]string, len(hits))
		for i, e := range hits {
			ids[i] = e.ID
		}

		return "", fmt.Sprintf("%q matches %d evaluators (ids: %s): use the id instead", want, len(hits), strings.Join(ids, ", "))
	}
}

// buildPlaygroundRunInput checks the config against the account's providers and
// evaluators and turns it into the run input. It reports every problem found.
func buildPlaygroundRunInput(cfg playgroundRunConfig, file string, providers []playgroundProvider, evaluators []playgroundEvaluator) (playgroundRunInput, error) {
	var problems []playgroundConfigProblem

	add := func(path, format string, args ...interface{}) {
		problems = append(problems, playgroundConfigProblem{Path: path, Text: fmt.Sprintf(format, args...)})
	}

	if cfg.SchemaVersion == nil || *cfg.SchemaVersion != playgroundRunConfigVersion {
		add("schemaVersion", "must be %d", playgroundRunConfigVersion)
	}

	if len(cfg.Variants) == 0 {
		add("variants", "needs at least one variant")
	}

	if len(cfg.Variants) > playgroundMaxVariants {
		add("variants", "a run can have at most %d variants, the config has %d", playgroundMaxVariants, len(cfg.Variants))
	}

	if len(cfg.Inputs) > playgroundMaxInputs {
		add("inputs", "a run can have at most %d inputs, the config has %d", playgroundMaxInputs, len(cfg.Inputs))
	}

	hasDataset := cfg.Dataset != nil || strings.TrimSpace(cfg.DatasetFile) != ""
	datasetFile := strings.TrimSpace(cfg.DatasetFile)

	var dataset *playgroundRunDataset

	switch {
	case cfg.Dataset != nil && datasetFile != "":
		add("dataset", "use either dataset or datasetFile, not both")
	case cfg.Dataset != nil:
		var found []string

		dataset, found = checkPlaygroundDataset(*cfg.Dataset)
		for _, f := range found {
			add("dataset", "%s", f)
		}
	case datasetFile != "":
		var found []string

		// A relative path is read from the folder of the run file, so a run file and its dataset file can be moved together.
		if !filepath.IsAbs(datasetFile) && file != "" && file != "-" {
			datasetFile = filepath.Join(filepath.Dir(file), datasetFile)
		}

		dataset, found = readPlaygroundDatasetFile(datasetFile)
		for _, f := range found {
			add("datasetFile", "%s: %s", datasetFile, f)
		}
	}

	if hasDataset && len(cfg.Inputs) > 0 {
		add("inputs", "the config has both inputs and a dataset: the service would use only the inputs and ignore the dataset's rows, so keep one of them")
	}

	providerNames := make([]string, len(providers))
	for i, p := range providers {
		providerNames[i] = p.Name
	}

	out := playgroundRunInput{Dataset: dataset}
	used := map[string]bool{}

	for i, v := range cfg.Variants {
		at := fmt.Sprintf("variants[%d]", i)
		variation := playgroundRunVariation{
			VariationID: fmt.Sprintf("variant_%d", i+1),
			LabelName:   strings.TrimSpace(v.Label),
			ModelID:     strings.TrimSpace(v.Model.ID),
			ModelParams: []playgroundRunKV{},
		}

		switch name := strings.TrimSpace(v.Model.Provider); {
		case name == "":
			add(at+".model.provider", "is required. %s", providerHint("", providerNames))
		default:
			var hit *playgroundProvider

			// The id first, then the exact name, then the name in any case: the first of these that matches
			// anything decides, and several matches at that step are refused, not guessed.
			matches := matchProviders(providers, func(p playgroundProvider) bool { return p.ID == name })
			if len(matches) == 0 {
				matches = matchProviders(providers, func(p playgroundProvider) bool { return p.Name == name })
			}

			if len(matches) == 0 {
				matches = matchProviders(providers, func(p playgroundProvider) bool { return strings.EqualFold(p.Name, name) })
			}

			if len(matches) == 1 {
				hit = &matches[0]
			}

			if len(matches) > 1 {
				ids := make([]string, len(matches))
				for j, m := range matches {
					ids[j] = m.ID
				}

				add(at+".model.provider", "%q matches %d providers (ids: %s): use the id of the one you mean", v.Model.Provider, len(matches), strings.Join(ids, ", "))
			} else if hit == nil {
				text := fmt.Sprintf("provider %q not found. %s", v.Model.Provider, providerHint(name, providerNames))
				if c := closest(name, providerNames); c != "" {
					text += fmt.Sprintf(". Did you mean %q?", c)
				}

				add(at+".model.provider", "%s", text)
			} else {
				variation.ProviderID = hit.ID
			}
		}

		if variation.ModelID == "" {
			add(at+".model.id", "is required")
		}

		keys := make([]string, 0, len(v.Params))
		for k := range v.Params {
			keys = append(keys, k)
		}

		sort.Strings(keys)

		for _, k := range keys {
			if strings.TrimSpace(k) == "" {
				add(at+".params", "has a parameter with no name")

				continue
			}

			if !isScalarParam(v.Params[k]) {
				add(at+".params."+k, "must be a number, text or true or false, not a list or an object")

				continue
			}

			// A setting left blank is not sent, as the playground UI does (it drops empty values).
			if value := paramString(v.Params[k]); value != "" {
				variation.ModelParams = append(variation.ModelParams, playgroundRunKV{Key: k, Value: value})
			}
		}

		if len(v.Messages) == 0 || len(v.Messages) > playgroundMaxBlocksPerVariant {
			add(at+".messages", "needs between 1 and %d messages, has %d", playgroundMaxBlocksPerVariant, len(v.Messages))
		}

		hasUser := false

		for j, m := range v.Messages {
			mat := fmt.Sprintf("%s.messages[%d]", at, j)
			role := strings.ToUpper(strings.TrimSpace(m.Role))

			if !playgroundMessageRoles[role] {
				add(mat+".role", "%q is not a role: use system, user or assistant", m.Role)
			}

			if role == "USER" {
				hasUser = true
			}

			if strings.TrimSpace(m.Content) == "" {
				add(mat+".content", "is empty")
			}

			for _, match := range playgroundVariablePattern.FindAllStringSubmatch(m.Content, -1) {
				used[match[1]] = true

				// A dataset gives the values of the placeholders, so inputs are only checked without one.
				if hasDataset && len(cfg.Inputs) == 0 {
					continue
				}

				for k, in := range cfg.Inputs {
					if _, ok := in.Values[match[1]]; !ok {
						add(mat+".content", "uses {{%s}} but inputs[%d].values has no %q", match[1], k, match[1])
					}
				}

				if len(cfg.Inputs) == 0 {
					add(mat+".content", "uses {{%s}} but the config has no inputs or dataset", match[1])
				}
			}

			variation.Messages = append(variation.Messages, playgroundRunMessage{Role: role, Content: m.Content})
		}

		if len(v.Messages) > 0 && !hasUser {
			add(at+".messages", "needs at least one message with the role \"user\"")
		}

		out.Variations = append(out.Variations, variation)
	}

	for i, in := range cfg.Inputs {
		row := playgroundRunInputRow{InputID: fmt.Sprintf("input_%d", i+1), ExpectedOutput: in.ExpectedOutput, Context: in.Context, Values: []playgroundRunVariable{}}

		names := make([]string, 0, len(in.Values))
		for k := range in.Values {
			names = append(names, k)
		}

		sort.Strings(names)

		for _, k := range names {
			row.Values = append(row.Values, playgroundRunVariable{Name: k, Value: in.Values[k]})
		}

		out.Inputs = append(out.Inputs, row)
	}

	for i, e := range cfg.Evaluators {
		id, problem := resolveEvaluator(e, evaluators)
		if problem != "" {
			add(fmt.Sprintf("evaluators[%d]", i), "%s", problem)

			continue
		}

		out.Evaluators = append(out.Evaluators, id)
	}

	if len(problems) > 0 {
		return playgroundRunInput{}, &playgroundConfigError{File: file, Problems: problems}
	}

	return out, nil
}

// loadPlaygroundRunInput reads the providers and evaluators of the account and builds the run input from a config.
func loadPlaygroundRunInput(ctx context.Context, graph playgroundGraphFunc, accountID int, file string, cfg playgroundRunConfig) (playgroundRunInput, error) {
	providers, err := listPlaygroundProviderNames(ctx, graph, accountID)
	if err != nil {
		return playgroundRunInput{}, err
	}

	evaluators, err := listPlaygroundEvaluators(ctx, graph, accountID)
	if err != nil {
		return playgroundRunInput{}, err
	}

	return buildPlaygroundRunInput(cfg, file, providers, evaluators)
}

// writeNewPrivateFile writes a file that only the owner can read (it can hold prompts). It never replaces a file.
func writeNewPrivateFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists: remove it or choose another --output-file", path)
		}

		return fmt.Errorf("failed to create %s: %w", path, err)
	}

	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)

		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	return nil
}

// savePlaygroundTemplate writes the run config template, or with dataset the dataset template, to path
// (a default name when empty) and returns the path and what to do next.
func savePlaygroundTemplate(path string, dataset bool) (string, string, error) {
	data := []byte(playgroundRunConfigExample)
	next := "Edit it, then check it with:\n  newrelic aimonitoring playground run --file %s --dry-run\nand start the run with:\n  newrelic aimonitoring playground run --file %s"

	if dataset {
		data = playgroundDatasetExampleJSON()
		next = "Fill it in, then put its name in the \"datasetFile\" entry of your run file (%[1]s)."

		if path == "" {
			path = playgroundDatasetExampleFile
		}
	} else if path == "" {
		path = playgroundRunSaveFile
	}

	if err := writeNewPrivateFile(path, data); err != nil {
		return "", "", err
	}

	if dataset {
		return path, fmt.Sprintf(next, path), nil
	}

	return path, fmt.Sprintf(next, path, path), nil
}

// matchProviders returns the providers the test accepts.
func matchProviders(providers []playgroundProvider, accept func(playgroundProvider) bool) []playgroundProvider {
	var out []playgroundProvider

	for _, p := range providers {
		if accept(p) {
			out = append(out, p)
		}
	}

	return out
}
