package aimonitoring

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var datasetCSVModes = []aimonitoring.AimDatasetCsvMode{
	aimonitoring.AimDatasetCsvModeTypes.TEXT,
	aimonitoring.AimDatasetCsvModeTypes.SINGLE_TURN,
}

var (
	datasetCreateCSVName        string
	datasetCreateCSVMode        string
	datasetCreateCSVFile        string
	datasetCreateCSVInputCols   []string
	datasetCreateCSVExpectedCol string
	datasetCreateCSVContextCol  string
	datasetCreateCSVDescription string
)

var cmdDatasetCreateCSV = &cobra.Command{
	Use:   "create-csv",
	Short: "Create an AI Monitoring dataset from a CSV file",
	Long: `Create an AI Monitoring dataset from a CSV file

The create-csv command creates a new dataset in the current account from a CSV file
whose first row is a header. Each following row becomes one record. --input-cols names
the columns that make up a record's input (exactly one for TEXT, one or more for
SINGLE_TURN); --expected-col and --context-col optionally name the columns holding its
expected output and context.

  user question,product,answer,docs
  How do I search logs?,Logs,Use the Logs UI query bar,https://docs.newrelic.com/docs/logs

Every column named in the flags must match the header exactly, including spaces,
so typos fail before anything is sent. Quote names that contain spaces.
`,
	Example: `newrelic aimonitoring dataset create-csv --name "Support Questions" --mode SINGLE_TURN --file support.csv --input-cols "user question,product" --expected-col answer --context-col docs`,
	Args:    cobra.NoArgs,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.RequireActiveProfileAccountID()

		mapping := aimonitoring.AimDatasetCsvMappingInput{
			Mode:        aimonitoring.AimDatasetCsvMode(datasetCreateCSVMode),
			InputKeys:   datasetCreateCSVInputCols,
			ExpectedKey: datasetCreateCSVExpectedCol,
			ContextKey:  datasetCreateCSVContextCol,
		}

		result, err := createDatasetFromCSV(accountID, datasetCreateCSVName, datasetCreateCSVFile, datasetCreateCSVDescription, mapping)
		utils.LogIfFatal(err)

		utils.LogIfFatal(output.Print(result))
	},
}

func createDatasetFromCSV(accountID int, name, file, description string, mapping aimonitoring.AimDatasetCsvMappingInput) (*aimonitoring.AimDatasetCreateResult, error) {
	if !slices.Contains(datasetCSVModes, mapping.Mode) {
		return nil, fmt.Errorf("--mode must be one of: %v", datasetCSVModes)
	}
	if mapping.Mode == aimonitoring.AimDatasetCsvModeTypes.TEXT && len(mapping.InputKeys) != 1 {
		return nil, fmt.Errorf("--mode TEXT takes exactly one --input-cols column; use SINGLE_TURN for several")
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV file: %w", err)
	}
	// Spreadsheet exports often start with a UTF-8 BOM, which would otherwise become part of the first column name.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))

	if err := checkCSVColumns(data, mapping); err != nil {
		return nil, fmt.Errorf("CSV file %s: %w", file, err)
	}

	input := aimonitoring.AimDatasetCreateFromCsvInput{
		Name:        name,
		Description: description,
		Csv:         string(data),
		Mapping:     mapping,
		Scope: aimonitoring.AimDatasetScopeInput{
			ID:   strconv.Itoa(accountID),
			Type: aimonitoring.AimDatasetScopeTypeTypes.ACCOUNT,
		},
	}

	result, err := client.NRClient.AIMonitoring.AimDatasetCreateFromCsvWithContext(utils.SignalCtx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create dataset: %w", err)
	}

	return result, nil
}

// checkCSVColumns verifies every mapped column is in the header and at least one record follows it.
func checkCSVColumns(data []byte, mapping aimonitoring.AimDatasetCsvMappingInput) error {
	r := csv.NewReader(bytes.NewReader(data))
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("failed to read header row: %w", err)
	}
	if _, err := r.Read(); errors.Is(err, io.EOF) {
		return fmt.Errorf("no records after the header row")
	} else if err != nil {
		return fmt.Errorf("failed to parse CSV: %w", err)
	}

	cols := slices.Clone(mapping.InputKeys)
	for _, c := range []string{mapping.ExpectedKey, mapping.ContextKey} {
		if c != "" {
			cols = append(cols, c)
		}
	}
	for _, c := range cols {
		if !slices.Contains(header, c) {
			return fmt.Errorf("column %q not found in header %q", c, header)
		}
	}

	return nil
}

func init() {
	cmdDataset.AddCommand(cmdDatasetCreateCSV)
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVName, "name", "", "the display name of the dataset")
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVMode, "mode", "", "how the input columns are interpreted: TEXT or SINGLE_TURN")
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVFile, "file", "", "path to a CSV file with a header row")
	cmdDatasetCreateCSV.Flags().StringSliceVar(&datasetCreateCSVInputCols, "input-cols", nil, "comma-separated columns that make up each record's input")
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVExpectedCol, "expected-col", "", "the column holding each record's expected output")
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVContextCol, "context-col", "", "the column holding each record's context")
	cmdDatasetCreateCSV.Flags().StringVar(&datasetCreateCSVDescription, "description", "", "a description of the dataset's purpose")
	utils.LogIfError(cmdDatasetCreateCSV.MarkFlagRequired("name"))
	utils.LogIfError(cmdDatasetCreateCSV.MarkFlagRequired("mode"))
	utils.LogIfError(cmdDatasetCreateCSV.MarkFlagRequired("file"))
	utils.LogIfError(cmdDatasetCreateCSV.MarkFlagRequired("input-cols"))
}
