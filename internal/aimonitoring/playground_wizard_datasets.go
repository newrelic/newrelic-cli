package aimonitoring

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

// The dataset step follows the dataset picker of the playground UI: choose a dataset (a multi-turn
// dataset cannot be used in a playground run, so it is not offered), then a version (newest first,
// the latest marked), then up to five of its records.

const (
	// Same limit as the dataset picker of the playground UI.
	playgroundMaxDatasetRows = 5

	// A dataset can hold many records. Only the first ones are listed to choose from.
	playgroundDatasetRecordsShown = 100

	playgroundDatasetModeMultiTurn = "MULTI_TURN"
)

// playgroundDatasetRecord is one record, ready to be shown in a list. It has no id: a run refers
// to a row by its position in the version, which is its place in the list.
type playgroundDatasetRecord struct {
	Input    string
	Expected string

	// Values are the {{variables}} this record fills in, named as the service names them (see recordValues).
	Values map[string]string
}

// playgroundDatasetSource reads the datasets of the account.
type playgroundDatasetSource interface {
	Datasets() ([]dataset, error)
	Versions(datasetID string) ([]datasetVersion, error)
	Records(datasetID, versionID string, limit int) ([]playgroundDatasetRecord, error)
}

// accountDatasets reads the datasets with the same functions as the "dataset" commands.
type accountDatasets struct {
	accountID int
}

func (a accountDatasets) Datasets() ([]dataset, error) { return searchDatasets("") }

func (a accountDatasets) Versions(datasetID string) ([]datasetVersion, error) {
	return listDatasetVersions(datasetID)
}

func (a accountDatasets) Records(datasetID, versionID string, limit int) ([]playgroundDatasetRecord, error) {
	records, err := getDatasetRecords(a.accountID, datasetID, versionID, nil, limit)
	if err != nil {
		return nil, err
	}

	return toPlaygroundDatasetRecords(records), nil
}

func toPlaygroundDatasetRecords(records []aimonitoring.AimDatasetRecord) []playgroundDatasetRecord {
	out := make([]playgroundDatasetRecord, 0, len(records))

	for _, r := range records {
		out = append(out, playgroundDatasetRecord{Input: recordInputText(r.Input), Expected: r.Expected, Values: recordValues(r.Input)})
	}

	return out
}

// recordInputText finds the text to show for a record's input. The input is a list of
// variable sets; the "input" variable is shown when there is one, otherwise the first by name.
func recordInputText(raw interface{}) string {
	if list, ok := raw.([]interface{}); ok {
		if len(list) == 0 {
			return ""
		}

		raw = list[0]
	}

	if m, ok := raw.(map[string]interface{}); ok {
		if v, ok := m["input"]; ok {
			return fmt.Sprint(v)
		}

		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}

		sort.Strings(keys)

		if len(keys) > 0 {
			return fmt.Sprint(m[keys[0]])
		}

		return ""
	}

	if raw == nil {
		return ""
	}

	if s, ok := raw.(string); ok {
		return s
	}

	b, err := json.Marshal(raw)
	if err != nil {
		return fmt.Sprint(raw)
	}

	return string(b)
}

// recordValues are the {{variables}} a dataset record fills in, made the way the playground service makes them
// (DatasetRecordMapper), so a value typed for a run matches what the service would have read:
//   - a text record gives {{input}};
//   - one turn gives one {{variable}} per column;
//   - several turns give {{conversation}}.
func recordValues(raw interface{}) map[string]string {
	switch t := raw.(type) {
	case string:
		return map[string]string{"input": t}
	case []interface{}:
		switch {
		case len(t) == 0:
			return map[string]string{}
		case len(t) > 1:
			turns := make([]string, len(t))
			for i, turn := range t {
				turns[i] = formatTurn(turnValues(turn))
			}

			return map[string]string{"conversation": strings.Join(turns, "\n\n")}
		default:
			return turnValues(t[0])
		}
	}

	return map[string]string{}
}

// turnValues are the columns of one turn as text; a turn that is not an object of columns is {{input}}.
func turnValues(turn interface{}) map[string]string {
	obj, ok := turn.(map[string]interface{})
	if !ok {
		return map[string]string{"input": valueText(turn)}
	}

	out := map[string]string{}

	for name, v := range obj {
		if v != nil {
			out[name] = valueText(v)
		}
	}

	return out
}

// valueText writes a value as text: a string as it is, anything else as JSON.
func valueText(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}

	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}

	return string(b)
}

// formatTurn writes a turn as "Role: content" when it has both, otherwise as one "name: value" line per column.
func formatTurn(turn map[string]string) string {
	if role, content := turn["role"], turn["content"]; role != "" && content != "" {
		return strings.ToUpper(role[:1]) + role[1:] + ": " + content
	}

	names := make([]string, 0, len(turn))
	for n := range turn {
		names = append(names, n)
	}

	sort.Strings(names)

	lines := make([]string, len(names))
	for i, n := range names {
		lines[i] = n + ": " + turn[n]
	}

	return strings.Join(lines, "\n")
}

func shorten(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n]) + "..."
	}

	return s
}

func datasetLabel(d dataset) string {
	label := d.Name
	if d.LatestVersion > 0 {
		label += fmt.Sprintf(" · v%d", d.LatestVersion)
	}

	if len(d.Variables) > 0 {
		label += " · " + shorten(strings.Join(d.Variables, ", "), 50)
	}

	return label
}

func versionLabel(v datasetVersion, latestID string) string {
	label := fmt.Sprintf("v%d", v.Version)

	if v.RecordCount != nil {
		noun := "records"
		if *v.RecordCount == 1 {
			noun = "record"
		}

		label += fmt.Sprintf(" · %d %s", *v.RecordCount, noun)
	}

	if v.ID == latestID {
		label += " · Latest"
	}

	if v.Metadata.UpdatedAt != nil {
		label += " · updated " + time.UnixMilli(*v.Metadata.UpdatedAt).Format("Jan 2, 2006")
	}

	if v.Message != nil && strings.TrimSpace(*v.Message) != "" {
		label += " · " + shorten(*v.Message, 40)
	}

	return label
}

// recordLabel shows a record with its row position in the version. The run takes the position
// (0 is the first row), exactly as the playground UI's dataset picker numbers rows, and not the
// record's own id; the results name each row by the same number (inputId).
func recordLabel(position int, r playgroundDatasetRecord) string {
	label := fmt.Sprintf("#%d  %s", position, shorten(r.Input, 60))
	if strings.TrimSpace(r.Expected) != "" {
		label += "  →  expected: " + shorten(r.Expected, 40)
	}

	return label
}

// datasetVariableNames are the {{variables}} the rows of a dataset can fill: one per column of a
// single-turn dataset, and {{input}} for a text dataset.
func datasetVariableNames(d dataset) []string {
	if len(d.Variables) > 0 {
		return d.Variables
	}

	if strings.EqualFold(d.Mode, "TEXT") {
		return []string{"input"}
	}

	return nil
}

// promptVariableSet is the set of {{variables}} the prompts of the variations use.
func promptVariableSet(variations []playgroundRunVariation) map[string]bool {
	used := map[string]bool{}

	for _, v := range variations {
		for _, m := range v.Messages {
			for _, match := range playgroundVariablePattern.FindAllStringSubmatch(m.Content, -1) {
				used[match[1]] = true
			}
		}
	}

	return used
}

// anyUsed reports whether one of the names is in the set.
func anyUsed(names []string, used map[string]bool) bool {
	for _, n := range names {
		if used[n] {
			return true
		}
	}

	return false
}

// playgroundDatasetPick is the dataset, version and rows the user chose.
type playgroundDatasetPick struct {
	Dataset *playgroundRunDataset
	Info    dataset
	Rows    []playgroundPickedRow
}

// playgroundPickedRow is a chosen row: its position in the version and the values it fills in.
type playgroundPickedRow struct {
	Position int
	Values   map[string]string
}

// columns are the names the chosen rows can fill in, sorted. The rows' own values are used when they have any,
// otherwise the columns the dataset lists.
func (p *playgroundDatasetPick) columns() []string {
	seen := map[string]bool{}
	names := []string{}

	for _, r := range p.Rows {
		for n := range r.Values {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}

	if len(names) == 0 {
		names = append(names, datasetVariableNames(p.Info)...)
	}

	sort.Strings(names)

	return names
}

// askDataset offers the datasets of the account and then makes the run's rows from what was chosen. The prompts
// are checked against the dataset's columns: a {{name}} the dataset does not have is replaced by a column, given a
// value, or left as plain text, as the user decides.
//
// It returns the dataset reference to send (nil when there is none), typed rows when the user gave values for names
// the dataset lacks (the dataset reference is then not sent, as the playground page does: the rows carry the values),
// and the variations, whose prompts may have had a name replaced.
func (w *playgroundWizard) askDataset(variations []playgroundRunVariation) (*playgroundRunDataset, []playgroundRunInputRow, []playgroundRunVariation, error) {
	var pick *playgroundDatasetPick

	for {
		if pick == nil {
			var err error

			if pick, err = w.pickDataset(); err != nil || pick == nil {
				return nil, nil, variations, err
			}
		}

		ds, inputs, vars, err := w.reconcileDataset(pick, variations)

		switch {
		case errors.Is(err, errDatasetEditPrompts):
			if variations, err = w.editPrompts(variations); err != nil {
				return nil, nil, variations, err
			}
		case errors.Is(err, errDatasetPickAnother):
			pick = nil
		case errors.Is(err, errDatasetDrop):
			w.say("Continuing without the dataset, as the playground does.")

			return nil, nil, variations, nil
		default:
			return ds, inputs, vars, err
		}
	}
}

// What the user chose when the prompts and the dataset do not fit: askDataset acts on these.
var (
	errDatasetEditPrompts = errors.New("edit the prompts")
	errDatasetPickAnother = errors.New("pick another dataset")
	errDatasetDrop        = errors.New("continue without the dataset")
)

// editPrompts asks for each prompt of each variant again, offering to keep the one it has.
func (w *playgroundWizard) editPrompts(variations []playgroundRunVariation) ([]playgroundRunVariation, error) {
	out := make([]playgroundRunVariation, len(variations))

	for i, v := range variations {
		msgs := []playgroundRunMessage{}

		for _, m := range v.Messages {
			what := strings.ToLower(m.Role) + " prompt"
			label := strings.ToUpper(what[:1]) + what[1:]

			if len(variations) > 1 {
				label += " of " + v.LabelName
			}

			text, err := w.askPrompt(label, what, m.Content, strings.EqualFold(m.Role, "USER"))
			if err != nil {
				return variations, err
			}

			if strings.TrimSpace(text) != "" {
				m.Content = text
				msgs = append(msgs, m)
			}
		}

		v.Messages = msgs
		out[i] = v
	}

	return out, nil
}

// pickDataset asks for a dataset, a version and the rows. It returns nil when the user does not want a dataset.
func (w *playgroundWizard) pickDataset() (*playgroundDatasetPick, error) {
	use, err := w.prompt.Confirm("Do you want to use a dataset?", false)
	if err != nil || !use {
		return nil, err
	}

	if w.datasets == nil {
		w.say("The datasets of the account cannot be read here: continuing without a dataset.")

		return nil, nil
	}

	all, err := w.datasets.Datasets()
	if err != nil {
		return nil, fmt.Errorf("failed to read the datasets: %w", err)
	}

	usable := []dataset{}

	for _, d := range all {
		if d.Mode != playgroundDatasetModeMultiTurn {
			usable = append(usable, d)
		}
	}

	if len(usable) == 0 {
		w.say("The account has no datasets a run can use.")

		return nil, nil
	}

	slices.SortStableFunc(usable, func(a, b dataset) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	labels := make([]string, len(usable))
	for i, d := range usable {
		labels[i] = datasetLabel(d)
	}

	di, err := w.prompt.Select("Dataset (type to filter)", labels, 0)
	if err != nil {
		return nil, err
	}

	chosen := usable[di]

	versions, err := w.datasets.Versions(chosen.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to read the versions of %s: %w", chosen.Name, err)
	}

	if len(versions) == 0 {
		w.say("The dataset %q has no versions.", chosen.Name)

		return nil, nil
	}

	// Newest first, as in the UI.
	slices.SortStableFunc(versions, func(a, b datasetVersion) int { return cmp.Compare(b.Version, a.Version) })

	vlabels := make([]string, len(versions))
	for i, v := range versions {
		vlabels[i] = versionLabel(v, chosen.LatestVersionID)
	}

	vi, err := w.prompt.Select("Version of "+chosen.Name, vlabels, 0)
	if err != nil {
		return nil, err
	}

	version := versions[vi]

	records, err := w.datasets.Records(chosen.ID, version.ID, playgroundDatasetRecordsShown)
	if err != nil {
		return nil, fmt.Errorf("failed to read the records of %s v%d: %w", chosen.Name, version.Version, err)
	}

	if len(records) == 0 {
		w.say("Version v%d of %q has no records.", version.Version, chosen.Name)

		return nil, nil
	}

	if version.RecordCount != nil && *version.RecordCount > len(records) {
		w.say("Showing the first %d of %d records.", len(records), *version.RecordCount)
	}

	return w.pickRows(chosen, version, records)
}

// pickRows asks which records of the version to run (1 to 5) and returns the pick.
func (w *playgroundWizard) pickRows(chosen dataset, version datasetVersion, records []playgroundDatasetRecord) (*playgroundDatasetPick, error) {
	rlabels := make([]string, len(records))
	for i, r := range records {
		rlabels[i] = recordLabel(i, r)
	}

	for {
		picked, err := w.prompt.MultiSelect(
			fmt.Sprintf("Records to run (choose 1 to %d: space to select, Enter to confirm)", playgroundMaxDatasetRows),
			rlabels, 1, playgroundMaxDatasetRows)
		if err != nil {
			return nil, err
		}

		if len(picked) == 0 || len(picked) > playgroundMaxDatasetRows {
			w.say("Choose between 1 and %d records.", playgroundMaxDatasetRows)

			continue
		}

		rows := make([]string, len(picked))
		out := make([]playgroundPickedRow, len(picked))

		for i, p := range picked {
			// The service takes the 0-based position of the row in the version, not the record id.
			rows[i] = strconv.Itoa(p)
			out[i] = playgroundPickedRow{Position: p, Values: records[p].Values}
		}

		return &playgroundDatasetPick{
			Dataset: &playgroundRunDataset{DatasetEntityGuid: chosen.ID, DatasetEntityVersion: version.ID, Rows: rows},
			Info:    chosen,
			Rows:    out,
		}, nil
	}
}

// reconcileDataset checks the {{names}} of the prompts against the columns of the chosen rows.
func (w *playgroundWizard) reconcileDataset(pick *playgroundDatasetPick, variations []playgroundRunVariation) (*playgroundRunDataset, []playgroundRunInputRow, []playgroundRunVariation, error) {
	cols := pick.columns()
	colSet := map[string]bool{}

	for _, c := range cols {
		colSet[c] = true
	}

	// Without the names of the columns there is nothing to compare the prompts with.
	if len(cols) == 0 {
		return pick.Dataset, nil, variations, nil
	}

	used := promptVariableSet(variations)

	// No {{name}} at all: the rows change nothing, and every row would send the same prompt.
	if len(used) == 0 {
		return w.keepUselessDataset(pick, variations, cols)
	}

	unmatched := []string{}

	for name := range used {
		if !colSet[name] {
			unmatched = append(unmatched, name)
		}
	}

	sort.Strings(unmatched)

	typed := map[string]string{}
	renamed := map[string]string{}

	for _, name := range unmatched {
		w.say("\n{{%s}} is not a column of this dataset. Its columns are: %s.", name, strings.Join(cols, ", "))

		options := []string{}
		actions := []string{}

		if len(cols) > 0 {
			options = append(options, fmt.Sprintf("Use a column of the dataset instead (replaces {{%s}} in your prompts)", name))
			actions = append(actions, "column")
		}

		options = append(options,
			fmt.Sprintf("Type a value for {{%s}} (the same value for every row)", name),
			fmt.Sprintf("Leave {{%s}} as it is (it is sent as plain text)", name),
			"Edit the prompt",
			"Choose another dataset",
			"Continue without a dataset")
		actions = append(actions, "value", "leave", "edit", "another", "drop")

		choice, err := w.prompt.Select(fmt.Sprintf("What should {{%s}} be?", name), options, 0)
		if err != nil {
			return nil, nil, variations, err
		}

		switch actions[choice] {
		case "column":
			ci, err := w.prompt.Select(fmt.Sprintf("Which column replaces {{%s}}?", name), cols, 0)
			if err != nil {
				return nil, nil, variations, err
			}

			renamed[name] = cols[ci]
		case "value":
			val, err := w.prompt.Input(fmt.Sprintf("Value for {{%s}}", name), "", func(s string) error {
				if strings.TrimSpace(s) == "" {
					return errors.New("a value is required")
				}

				return nil
			})
			if err != nil {
				return nil, nil, variations, err
			}

			typed[name] = val
		case "edit":
			return nil, nil, variations, errDatasetEditPrompts
		case "another":
			return nil, nil, variations, errDatasetPickAnother
		case "drop":
			return nil, nil, variations, errDatasetDrop
		}
	}

	variations = renameVariables(variations, renamed)

	// Nothing in the prompts comes from the dataset, and nothing is typed: the rows would change nothing.
	if len(typed) == 0 && !anyUsed(cols, promptVariableSet(variations)) {
		return w.keepUselessDataset(pick, variations, cols)
	}

	if len(typed) == 0 {
		return pick.Dataset, nil, variations, nil
	}

	// A value typed for a name the dataset lacks means the rows carry the values, and the dataset itself is not
	// sent: the playground page does the same, so the service never re-reads rows over what the user typed.
	w.say("\nBecause you gave a value for a name the dataset lacks, the rows of the dataset are sent together with your values, and the dataset itself is not referenced (as the playground page does).")

	return nil, typedRows(pick, promptVariableSet(variations), typed), variations, nil
}

// keepUselessDataset warns that the rows would change nothing and asks whether to go on with the dataset anyway.
func (w *playgroundWizard) keepUselessDataset(pick *playgroundDatasetPick, variations []playgroundRunVariation, cols []string) (*playgroundRunDataset, []playgroundRunInputRow, []playgroundRunVariation, error) {
	w.say("\nNone of your prompts uses a column of this dataset, so its rows would not change what is sent.")

	if len(cols) > 0 {
		w.say("The dataset has: %s. Put one of them in a prompt, for example {{%s}}.", strings.Join(cols, ", "), cols[0])
	}

	choice, err := w.prompt.Select("What do you want to do?", []string{
		"Edit the prompt (to use a column of the dataset)",
		"Choose another dataset",
		"Use the dataset anyway",
		"Continue without the dataset",
	}, 0)
	if err != nil {
		return nil, nil, variations, err
	}

	switch choice {
	case 0:
		return nil, nil, variations, errDatasetEditPrompts
	case 1:
		return nil, nil, variations, errDatasetPickAnother
	case 2:
		return pick.Dataset, nil, variations, nil
	}

	return nil, nil, variations, errDatasetDrop
}

// renameVariables writes {{old}} as {{new}} in every message of the variations. The input is not modified.
func renameVariables(variations []playgroundRunVariation, renamed map[string]string) []playgroundRunVariation {
	if len(renamed) == 0 {
		return variations
	}

	out := make([]playgroundRunVariation, len(variations))

	for i, v := range variations {
		v.Messages = append([]playgroundRunMessage{}, v.Messages...)

		for j, m := range v.Messages {
			for old, col := range renamed {
				m.Content = strings.ReplaceAll(m.Content, "{{"+old+"}}", "{{"+col+"}}")
			}

			v.Messages[j] = m
		}

		out[i] = v
	}

	return out
}

// typedRows make one input row for each chosen row: the values the row fills in (only the names the prompts use,
// like the playground page) plus the typed values.
func typedRows(pick *playgroundDatasetPick, used map[string]bool, typed map[string]string) []playgroundRunInputRow {
	rows := make([]playgroundRunInputRow, len(pick.Rows))

	for i, r := range pick.Rows {
		values := map[string]string{}

		for n, v := range r.Values {
			if used[n] {
				values[n] = v
			}
		}

		for n, v := range typed {
			values[n] = v
		}

		names := make([]string, 0, len(values))
		for n := range values {
			names = append(names, n)
		}

		sort.Strings(names)

		row := playgroundRunInputRow{InputID: strconv.Itoa(r.Position), Values: make([]playgroundRunVariable, 0, len(names))}
		for _, n := range names {
			row.Values = append(row.Values, playgroundRunVariable{Name: n, Value: values[n]})
		}

		rows[i] = row
	}

	return rows
}
