package cmd

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// comicsSchema is a second collection, for --collections to leave out.
const comicsSchema = `[collection]
name         = "comics"
display_name = "Comics"

[[fields]]
name     = "title"
type     = "string"
required = true
web      = true
`

// newImportedRecords makes a home whose records collection holds recordsCSV,
// beside an empty comics collection.
func newImportedRecords(t *testing.T) string {
	t.Helper()
	home := newRecords(t)
	writeTestFile(t, home, filepath.Join(".graydex", "comics", "schema.toml"), comicsSchema)
	path := writeTestFile(t, t.TempDir(), "records.csv", recordsCSV)
	mustRun(t, home, "import", "records", path)
	return home
}

func TestExport(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		args   []string
		output string
		check  func(t *testing.T, output string)
	}{
		{
			name:   "csv --output writes a header and each item",
			args:   []string{"export", "csv", "records"},
			output: "out.csv",
			check: func(t *testing.T, output string) {
				records := readCSV(t, output)
				if len(records) != 3 {
					t.Errorf("%s holds %d line(s), want a header and 2 items", output, len(records))
				}
			},
		},
		{
			name:   "json --output writes each item",
			args:   []string{"export", "json", "records"},
			output: "out.json",
			check: func(t *testing.T, output string) {
				var rows []map[string]any
				if err := json.Unmarshal(readFile(t, output), &rows); err != nil {
					t.Fatalf("%s does not parse as JSON: %v", output, err)
				}
				if len(rows) != 2 {
					t.Errorf("%s holds %d item(s), want 2", output, len(rows))
				}
			},
		},
		{
			name:   "web --output writes every collection with its ids",
			args:   []string{"export", "web"},
			output: "site",
			check: func(t *testing.T, output string) {
				page := string(readFile(t, filepath.Join(output, "index.html")))
				for _, want := range []string{`"name":"records"`, `"name":"comics"`, `"key":"id"`} {
					if !strings.Contains(page, want) {
						t.Errorf("index.html does not contain %s", want)
					}
				}
			},
		},
		{
			name:   "web --collections writes only those named",
			args:   []string{"export", "web", "--collections", "records"},
			output: "site",
			check: func(t *testing.T, output string) {
				page := string(readFile(t, filepath.Join(output, "index.html")))
				if !strings.Contains(page, `"name":"records"`) || strings.Contains(page, `"name":"comics"`) {
					t.Errorf("index.html does not hold records alone")
				}
			},
		},
		{
			name:   "web --summarise drops the id column",
			args:   []string{"export", "web", "--summarise"},
			output: "site",
			check: func(t *testing.T, output string) {
				page := string(readFile(t, filepath.Join(output, "index.html")))
				if strings.Contains(page, `"key":"id"`) {
					t.Errorf("index.html still has the id column")
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := newImportedRecords(t)
			output := filepath.Join(t.TempDir(), tc.output)

			args := append(tc.args, "--output", output)
			stdout, stderr := mustRun(t, home, args...)
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.Contains(stderr, "[+] Exported") {
				t.Errorf("stderr = %q, want the export reported", stderr)
			}
			tc.check(t, output)
		})
	}
}

func TestExportErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{name: "csv of a missing collection", args: []string{"export", "csv", "records"}},
		{name: "json of a missing collection", args: []string{"export", "json", "records"}},
		{name: "web with no collections", args: []string{"export", "web"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			output := filepath.Join(t.TempDir(), "out")
			stdout, _, err := run(t, t.TempDir(), append(tc.args, "--output", output)...)
			if err == nil {
				t.Fatal("graydex returned no error")
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
		})
	}
}

// Without --output each export writes into the working directory, so this
// test changes directory and cannot run in parallel with the others.
func TestExportDefaultsToTheWorkingDirectory(t *testing.T) {
	home := newImportedRecords(t)
	dir := t.TempDir()
	t.Chdir(dir)

	mustRun(t, home, "export", "csv", "records")
	mustRun(t, home, "export", "json", "records")
	mustRun(t, home, "export", "web")

	for _, want := range []string{"records.csv", "records.json", filepath.Join("graydex-export", "index.html")} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Errorf("export left no %s in the working directory: %v", want, err)
		}
	}
}

// readFile returns the contents of path, failing the test if it cannot.
func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// readCSV parses the CSV file at path.
func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	records, err := csv.NewReader(strings.NewReader(string(readFile(t, path)))).ReadAll()
	if err != nil {
		t.Fatalf("%s does not parse as CSV: %v", path, err)
	}
	return records
}
