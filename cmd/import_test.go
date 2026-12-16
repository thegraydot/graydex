package cmd

import (
	"strings"
	"testing"
)

func TestImport(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		file       string
		content    string
		flags      []string
		wantErr    bool
		wantItems  int
		wantStderr string
	}{
		{
			name:       "csv with its header detected",
			file:       "records.csv",
			content:    recordsCSV,
			wantItems:  2,
			wantStderr: "[+] Imported 2",
		},
		{
			name:      "csv without a header, mapped by position",
			file:      "records.csv",
			content:   "Fleetwood Mac,Rumours,LP,1\nPortishead,Dummy,LP,2\n",
			wantItems: 2,
		},
		{
			name:      "json array of objects",
			file:      "records.json",
			content:   `[{"artist":"Fleetwood Mac","title":"Rumours","format":"LP"},{"artist":"Portishead","title":"Dummy","format":"LP"}]`,
			wantItems: 2,
		},
		{
			// The first record becomes the header, so the second has no
			// artist or title
			name:    "--header takes the first row as the header",
			file:    "records.csv",
			content: "Fleetwood Mac,Rumours,LP,1\nPortishead,Dummy,LP,2\n",
			flags:   []string{"--header"},
			wantErr: true,
		},
		{
			// The header becomes a record, and "format" is not one of the
			// enum's values
			name:    "--no-header takes the first row as data",
			file:    "records.csv",
			content: recordsCSV,
			flags:   []string{"--no-header"},
			wantErr: true,
		},
		{
			// Both records share an artist, so the second is a duplicate
			name:      "--id makes each id from the fields named",
			file:      "records.csv",
			content:   "artist,title\nPortishead,Dummy\nPortishead,Portishead\n",
			flags:     []string{"--id", "artist"},
			wantItems: 1,
		},
		{
			name:    "a row that breaks the schema aborts the import",
			file:    "records.csv",
			content: recordsCSV + "Aphex Twin,Windowlicker,CD,1\n",
			wantErr: true,
		},
		{
			name:    "--header and --no-header together",
			file:    "records.csv",
			content: recordsCSV,
			flags:   []string{"--header", "--no-header"},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := newRecords(t)
			path := writeTestFile(t, t.TempDir(), tc.file, tc.content)

			args := append([]string{"import", "records", path}, tc.flags...)
			stdout, stderr, err := run(t, home, args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("graydex returned %v, want an error: %t\nstderr: %s", err, tc.wantErr, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tc.wantStderr)
			}
			if got := len(exportedRecords(t, home)); got != tc.wantItems {
				t.Errorf("collection holds %d item(s), want %d", got, tc.wantItems)
			}
		})
	}
}

// id_fields makes a second import of the same file add nothing.
func TestImportSkipsItemsAlreadyStored(t *testing.T) {
	t.Parallel()
	home := newRecords(t)
	path := writeTestFile(t, t.TempDir(), "records.csv", recordsCSV)

	mustRun(t, home, "import", "records", path)
	_, stderr := mustRun(t, home, "import", "records", path)

	if !strings.Contains(stderr, "skipped 2") {
		t.Errorf("stderr = %q, want both items reported as skipped", stderr)
	}
	if got := len(exportedRecords(t, home)); got != 2 {
		t.Errorf("collection holds %d item(s), want 2", got)
	}
}

func TestImportUnknownCollection(t *testing.T) {
	t.Parallel()
	path := writeTestFile(t, t.TempDir(), "records.csv", recordsCSV)
	stdout, _, err := run(t, t.TempDir(), "import", "records", path)
	if err == nil {
		t.Fatal("import into a missing collection returned no error")
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}
