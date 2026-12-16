package aimonitoring

import (
	"cmp"
	"encoding/json"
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
		out = append(out, playgroundDatasetRecord{Input: recordInputText(r.Input), Expected: r.Expected})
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

// askDataset offers the datasets of the account. It returns nil when the user does not want one.
// The variations are the prompts of the run, used to check that the dataset rows would be used at all.
func (w *playgroundWizard) askDataset(variations []playgroundRunVariation) (*playgroundRunDataset, error) {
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

	// Like the playground UI, a dataset none of whose columns appears in a prompt is not sent: its rows
	// would not change what is asked, and every row would run the same prompt.
	if vars := datasetVariableNames(chosen); len(vars) > 0 && !anyUsed(vars, promptVariableSet(variations)) {
		w.say("\nNone of your prompts uses a variable of this dataset, so its rows would not change what is sent. The dataset has: %s.", strings.Join(vars, ", "))
		w.say("Put one of them in a prompt, for example {{%s}}.", vars[0])

		keep, err := w.prompt.Confirm("Use the dataset anyway?", false)
		if err != nil {
			return nil, err
		}

		if !keep {
			w.say("Continuing without the dataset, as the playground does.")

			return nil, nil
		}
	}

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
		for i, p := range picked {
			// The service takes the 0-based position of the row in the version, not the record id.
			rows[i] = strconv.Itoa(p)
		}

		return &playgroundRunDataset{DatasetEntityGuid: chosen.ID, DatasetEntityVersion: version.ID, Rows: rows}, nil
	}
}
