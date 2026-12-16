package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchema(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		records    bool
		args       []string
		wantErr    bool
		wantStdout []string
		wantStderr []string
	}{
		{
			name:       "init writes a skeleton",
			args:       []string{"schema", "init", "comics"},
			wantStderr: []string{"[+]", "schema.toml"},
		},
		{
			name:    "init refuses to replace a schema",
			records: true,
			args:    []string{"schema", "init", "records"},
			wantErr: true,
		},
		{
			name:       "list prints each collection",
			records:    true,
			args:       []string{"schema", "list"},
			wantStdout: []string{"records", "Records", "4 fields"},
		},
		{
			name:       "list says when there are none",
			args:       []string{"schema", "list"},
			wantStderr: []string{"[*]"},
		},
		{
			name:       "validate accepts a valid schema",
			records:    true,
			args:       []string{"schema", "validate", "records"},
			wantStderr: []string{`"Records" is valid`},
		},
		{
			name:    "validate fails for a missing schema",
			args:    []string{"schema", "validate", "records"},
			wantErr: true,
		},
		{
			name:       "--debug writes diagnostics",
			records:    true,
			args:       []string{"schema", "validate", "records", "--debug"},
			wantStderr: []string{"level=DEBUG"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			if tc.records {
				home = newRecords(t)
			}
			stdout, stderr, err := run(t, home, tc.args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("graydex returned %v, want an error: %t\nstderr: %s", err, tc.wantErr, stderr)
			}
			if tc.wantErr && stdout != "" {
				t.Errorf("stdout = %q, want nothing on failure", stdout)
			}
			for _, want := range tc.wantStdout {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout = %q, want it to contain %q", stdout, want)
				}
			}
			for _, want := range tc.wantStderr {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, want)
				}
			}
		})
	}
}

// A schema made by init is where the next command finds it.
func TestSchemaInitWritesUnderHome(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	mustRun(t, home, "schema", "init", "comics")
	if _, err := os.Stat(filepath.Join(home, ".graydex", "comics", "schema.toml")); err != nil {
		t.Errorf("schema init left no schema under home: %v", err)
	}
}
