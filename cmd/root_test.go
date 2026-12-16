package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recordsSchema is the README's example collection.
const recordsSchema = `[collection]
name         = "records"
display_name = "Records"

id_fields = ["artist", "title"]

[[fields]]
name     = "artist"
type     = "string"
required = true
web      = true

[[fields]]
name     = "title"
type     = "string"
required = true
web      = true

[[fields]]
name   = "format"
type   = "enum"
values = ["LP", "EP", "Single"]
web    = true

[[fields]]
name    = "quantity"
type    = "int"
default = 1
web     = true
`

// recordsCSV holds two records under a header row.
const recordsCSV = `artist,title,format,quantity
Fleetwood Mac,Rumours,LP,1
Portishead,Dummy,LP,2
`

// run executes graydex with home as its home directory, and returns what it
// wrote to each stream.
func run(t *testing.T, home string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := NewRootCmd(home, &out, &errOut)
	root.SetArgs(args)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

// mustRun runs graydex and fails the test if it returns an error.
func mustRun(t *testing.T, home string, args ...string) (stdout, stderr string) {
	t.Helper()
	stdout, stderr, err := run(t, home, args...)
	if err != nil {
		t.Fatalf("graydex %s: %v\nstderr: %s", strings.Join(args, " "), err, stderr)
	}
	return stdout, stderr
}

// writeTestFile writes content to name in dir and returns its path.
func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// newRecords makes a home holding the records collection, empty.
func newRecords(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	writeTestFile(t, home, filepath.Join(".graydex", "records", "schema.toml"), recordsSchema)
	return home
}

// exportedRecords returns the records collection's items, read back through
// export json.
func exportedRecords(t *testing.T, home string) []map[string]any {
	t.Helper()
	path := filepath.Join(t.TempDir(), "records.json")
	mustRun(t, home, "export", "json", "records", "--output", path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatalf("export json wrote %q, which does not parse: %v", data, err)
	}
	return rows
}

func TestRoot(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		args       []string
		wantStdout string
		wantStderr string
		wantCode   int
	}{
		{name: "bare graydex prints usage and fails", wantStderr: "Usage:", wantCode: 1},
		{name: "version prints the version", args: []string{"version"}, wantStdout: "graydex "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, err := run(t, t.TempDir(), tc.args...)
			var ec *ExitCodeError
			switch {
			case tc.wantCode == 0 && err != nil:
				t.Fatalf("graydex returned %v", err)
			case tc.wantCode != 0 && (!errors.As(err, &ec) || ec.Code != tc.wantCode):
				t.Fatalf("graydex returned %v, want exit code %d", err, tc.wantCode)
			}
			if !strings.HasPrefix(stdout, tc.wantStdout) || (tc.wantStdout == "" && stdout != "") {
				t.Errorf("stdout = %q, want it to start with %q", stdout, tc.wantStdout)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tc.wantStderr)
			}
		})
	}
}
