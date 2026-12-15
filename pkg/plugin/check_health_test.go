package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// checkHealth runs the health check of a data source with the configuration.
func checkHealth(t *testing.T, config pluginConfig) *backend.CheckHealthResult {
	t.Helper()
	ds := sqliteDatasource{config}
	result, err := ds.CheckHealth(t.Context(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	return result
}

func TestCheckHealthShouldPass(t *testing.T) {
	testCases := []struct {
		name, pathPrefix string
		// path creates the file to check in the directory and returns the path to configure
		path func(t *testing.T, dir string) string
	}{
		{
			name:       "database",
			pathPrefix: "file:",
			path:       func(t *testing.T, dir string) string { return createDB(t, filepath.Join(dir, "my.db"), "") },
		},
		{
			name:       "empty file (an empty database)",
			pathPrefix: "file:",
			path: func(t *testing.T, dir string) string {
				path := filepath.Join(dir, "empty.db")
				_ = os.WriteFile(path, nil, 0o600)
				return path
			},
		},
		{
			name:       "path with URI characters without a path prefix",
			pathPrefix: "",
			path:       func(t *testing.T, dir string) string { return createDB(t, filepath.Join(dir, "my%20#.db"), "") },
		},
		{
			name:       "percent-encoded path with the file: prefix",
			pathPrefix: "file:",
			path: func(t *testing.T, dir string) string {
				createDB(t, filepath.Join(dir, "my db.db"), "")
				return filepath.Join(dir, "my%20db.db")
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			path := testCase.path(t, t.TempDir())

			result := checkHealth(t, pluginConfig{Path: path, PathPrefix: testCase.pathPrefix})

			if result.Status != backend.HealthStatusOk || result.Message != "Data source is working" {
				t.Errorf("expected a working data source, got - %s: %s", result.Status, result.Message)
			}
		})
	}
}

// snapshotDir returns all paths below dir with the content of the files (directories map to "/").
func snapshotDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			snapshot[path] = "/"
			return nil
		}
		content, err := os.ReadFile(path)
		snapshot[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatalf("Could not snapshot %s: %s", dir, err)
	}
	return snapshot
}

func TestCheckHealthShouldFailForInvalidPathsWithoutChangingTheFileSystem(t *testing.T) {
	testCases := []struct {
		name            string
		path            func(dir string) string
		expectedMessage string
		// expectedMessageWithFilePrefix overrides expectedMessage for the "file:" prefix
		expectedMessageWithFilePrefix string
	}{
		{
			name:            "missing file in an existing directory",
			path:            func(dir string) string { return filepath.Join(dir, "my.db") },
			expectedMessage: "no file exists at the file path",
		},
		{
			name:            "missing file with URI characters",
			path:            func(dir string) string { return filepath.Join(dir, "my%20#.db") },
			expectedMessage: "no file exists at the file path",
		},
		{
			name:            "missing file with a URI fragment",
			path:            func(dir string) string { return filepath.Join(dir, "my.db#fragment") },
			expectedMessage: "no file exists at the file path",
		},
		{
			// mode=rwc would create the file
			name:            "missing file with a URI query",
			path:            func(dir string) string { return filepath.Join(dir, "my.db?mode=rwc") },
			expectedMessage: "no file exists at the file path",
		},
		{
			name:            "missing directories",
			path:            func(dir string) string { return filepath.Join(dir, "missing", "nested", "my.db") },
			expectedMessage: "no file exists at the file path",
		},
		{
			name:            "missing file with a path starting with //",
			path:            func(dir string) string { return "/" + filepath.Join(dir, "my.db") },
			expectedMessage: "no file exists at the file path",
			// with the "file:" prefix, the path is a URI and "//" starts its authority
			expectedMessageWithFilePrefix: "invalid uri authority",
		},
		{
			name: "path below a file",
			path: func(dir string) string {
				_ = os.WriteFile(filepath.Join(dir, "file"), []byte("content"), 0o600)
				return filepath.Join(dir, "file", "my.db")
			},
			expectedMessage: "no file exists at the file path",
		},
		{
			name:            "directory",
			path:            func(dir string) string { return dir },
			expectedMessage: "it may be a directory",
		},
		{
			name: "file that is not a database",
			path: func(dir string) string {
				path := filepath.Join(dir, "text.db")
				_ = os.WriteFile(path, []byte("not a sqlite db"), 0o600)
				return path
			},
			expectedMessage: "file is not a database",
		},
	}

	for _, pathPrefix := range []string{"", "file:"} {
		for _, pathOptions := range []string{"", "_pragma=query_only(1)"} {
			for _, testCase := range testCases {
				name := fmt.Sprintf("%s (prefix %q, options %q)", testCase.name, pathPrefix, pathOptions)
				t.Run(name, func(t *testing.T) {
					dir := t.TempDir()
					path := testCase.path(dir)
					before := snapshotDir(t, dir)

					result := checkHealth(t, pluginConfig{Path: path, PathPrefix: pathPrefix, PathOptions: pathOptions})

					if result.Status != backend.HealthStatusError {
						t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
					}
					expectedMessage := testCase.expectedMessage
					if pathPrefix == "file:" && testCase.expectedMessageWithFilePrefix != "" {
						expectedMessage = testCase.expectedMessageWithFilePrefix
					}
					if !strings.Contains(result.Message, expectedMessage) {
						t.Errorf("Expected message to contain %q, but got: %s", expectedMessage, result.Message)
					}
					if after := snapshotDir(t, dir); !reflect.DeepEqual(before, after) {
						t.Errorf("The file system changed during the check:\nbefore: %v\nafter:  %v", before, after)
					}
				})
			}
		}
	}
}

func TestCheckHealthShouldFailForAMissingRelativePathWithoutCreatingIt(t *testing.T) {
	for _, pathPrefix := range []string{"", "file:"} {
		t.Run(fmt.Sprintf("prefix %q", pathPrefix), func(t *testing.T) {
			path := "missing-relative-dir-of-health-check-test/my.db"

			result := checkHealth(t, pluginConfig{Path: path, PathPrefix: pathPrefix})

			if result.Status != backend.HealthStatusError ||
				!strings.Contains(result.Message, "no file exists at the file path") {
				t.Errorf("Expected a missing file error, but got - %s: %s", result.Status, result.Message)
			}
			if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
				t.Errorf("The directory of the relative path was created during the check")
			}
		})
	}
}

func TestCheckHealthShouldFailForBlockedPaths(t *testing.T) {
	t.Setenv("GF_PLUGIN_BLOCK_LIST", "secret")

	testCases := []struct{ name, pathPrefix, path, expectedMessage string }{
		{"term of GF_PLUGIN_BLOCK_LIST", "file:", "/some/root/path/secret-database.db", "path contains blocked term from GF_PLUGIN_BLOCK_LIST"},
		// "grafana.db" (default blocklist) only appears in the concatenated path prefix and path
		{"blocked term split across the prefix and the path", "file:/var/lib/graf", "ana.db", "path contains blocked term"},
		{"malformed URL encoding", "file:", "/fixtures/g%72afana.db#%zz", `invalid URL escape "%zz"`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := checkHealth(t, pluginConfig{Path: testCase.path, PathPrefix: testCase.pathPrefix})

			if result.Status != backend.HealthStatusError || !strings.Contains(result.Message, testCase.expectedMessage) {
				t.Errorf("expected an error containing %q, got - %s: %s", testCase.expectedMessage, result.Status, result.Message)
			}
		})
	}
}

func TestCheckHealthOfAnAttachLimitAboveZero(t *testing.T) {
	testCases := []struct {
		name, allowAttachLimitAboveZero string
		expectedStatus                  backend.HealthStatus
	}{
		{"disallowed by default", "", backend.HealthStatusError},
		{"allowed by the plugin configuration", "true", backend.HealthStatusOk},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO", testCase.allowAttachLimitAboveZero)
			dbPath := createTmpDB(t, "")

			result := checkHealth(t, pluginConfig{Path: dbPath, PathPrefix: "file:", AttachLimit: new(int64(1))})

			if result.Status != testCase.expectedStatus {
				t.Errorf("expected %s, got - %s: %s", testCase.expectedStatus, result.Status, result.Message)
			}
			if testCase.expectedStatus == backend.HealthStatusError &&
				!strings.Contains(result.Message, "An 'attach limit' above 0 is not allowed") {
				t.Errorf("unexpected message: %s", result.Message)
			}
		})
	}
}
