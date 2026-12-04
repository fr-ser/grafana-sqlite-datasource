package plugin

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

var ctx = context.Background()

func TestCheckHealthShouldPassForADB(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	dbPath := filepath.Join(dir, "my.db")

	db, _ := sql.Open("sqlite", dbPath)
	_, _ = db.Exec("CREATE TABLE test(id int);")
	_ = db.Close()

	ds := sqliteDatasource{pluginConfig{Path: dbPath, PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusOk {
		t.Errorf("Expected HealthStatusOk, but got - %s", result.Status)
	}
	if result.Message != "Data source is working" {
		t.Errorf("Unexpected message: %s", result.Message)
	}
}

func TestCheckHealthShouldFailForANotExistingFile(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	notExistingDbPath := filepath.Join(dir, "my.db")

	ds := sqliteDatasource{pluginConfig{Path: notExistingDbPath, PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "no file exists at the file path") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}

	_, err = os.Stat(notExistingDbPath)
	if !os.IsNotExist(err) {
		t.Errorf("File was created during check")
	}
}

func TestCheckHealthShouldFailForANotExistingFileWithoutPathPrefix(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	notExistingDbPath := filepath.Join(dir, "my.db")

	ds := sqliteDatasource{pluginConfig{Path: notExistingDbPath, PathPrefix: ""}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "no file exists at the file path") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}

	_, err = os.Stat(notExistingDbPath)
	if !os.IsNotExist(err) {
		t.Errorf("File was created during check")
	}
}

func TestCheckHealthShouldPassForAPathWithURICharactersWithoutPathPrefix(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	dbPath := filepath.Join(dir, "my%20#.db")

	db, _ := sql.Open("sqlite", dbPath)
	_, _ = db.Exec("CREATE TABLE test(id int);")
	_ = db.Close()
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("Test database was not created: %s", err)
	}

	ds := sqliteDatasource{pluginConfig{Path: dbPath, PathPrefix: ""}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusOk {
		t.Errorf("Expected HealthStatusOk, but got - %s: %s", result.Status, result.Message)
	}
}

func TestCheckHealthShouldFailForANotExistingFileWithURICharactersWithoutPathPrefix(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()

	ds := sqliteDatasource{pluginConfig{Path: filepath.Join(dir, "my%20#.db"), PathPrefix: ""}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "no file exists at the file path") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("Files were created during check: %v", entries)
	}
}

func TestCheckHealthShouldPassForAnEncodedURIPath(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()

	db, _ := sql.Open("sqlite", filepath.Join(dir, "my db.db"))
	_, _ = db.Exec("CREATE TABLE test(id int);")
	_ = db.Close()

	ds := sqliteDatasource{pluginConfig{Path: filepath.Join(dir, "my%20db.db"), PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusOk {
		t.Errorf("Expected HealthStatusOk, but got - %s: %s", result.Status, result.Message)
	}
}

func TestCheckHealthShouldFailForANotExistingFileWithURIFragmentOrQuery(t *testing.T) {
	for _, path := range []string{"my.db#fragment", "my.db?mode=rwc"} {
		t.Run(path, func(t *testing.T) {
			dir, _ := os.MkdirTemp("", "test-check-db")
			defer func() { _ = os.RemoveAll(dir) }()

			ds := sqliteDatasource{pluginConfig{Path: filepath.Join(dir, path), PathPrefix: "file:"}}
			result, err := ds.CheckHealth(ctx, nil)
			if err != nil {
				t.Errorf("Unexpected error - %s", err)
			}

			if result.Status != backend.HealthStatusError {
				t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
			}
			if !strings.Contains(result.Message, "no file exists at the file path") {
				t.Errorf("Unexpected error message: %s", result.Message)
			}

			entries, _ := os.ReadDir(dir)
			if len(entries) != 0 {
				t.Errorf("Files were created during check: %v", entries)
			}
		})
	}
}

func TestCheckHealthShouldFailForAFolder(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()

	ds := sqliteDatasource{pluginConfig{Path: dir, PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}

	if !strings.Contains(result.Message, "it may be a directory") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}
}

func TestCheckHealthShouldFailOnTextFile(t *testing.T) {
	f, _ := os.CreateTemp("", "test-check-db")
	defer func() { _ = syscall.Unlink(f.Name()) }()
	_, _ = f.WriteString("not a sqlite db")
	_ = f.Close()

	ds := sqliteDatasource{pluginConfig{Path: f.Name(), PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "file is not a database") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}
}

func TestCheckHealthShouldPassForAnEmptyFile(t *testing.T) {
	f, _ := os.CreateTemp("", "test-check-db")
	defer func() { _ = syscall.Unlink(f.Name()) }()

	ds := sqliteDatasource{pluginConfig{Path: f.Name(), PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusOk {
		t.Errorf("Expected HealthStatusOk, but got - %s", result.Status)
	}
}

func TestCheckHealthShouldFailWhenPathIsBlocked(t *testing.T) {
	dbPath := "/some/root/path/secret-database.db"

	originalValue := os.Getenv("GF_PLUGIN_BLOCK_LIST")
	defer func() {
		if originalValue == "" {
			_ = os.Unsetenv("GF_PLUGIN_BLOCK_LIST")
		} else {
			_ = os.Setenv("GF_PLUGIN_BLOCK_LIST", originalValue)
		}
	}()
	_ = os.Setenv("GF_PLUGIN_BLOCK_LIST", "secret")

	ds := sqliteDatasource{pluginConfig{Path: dbPath, PathPrefix: "file:"}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "path contains blocked term from GF_PLUGIN_BLOCK_LIST") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}
}

func TestCheckHealthShouldFailWhenBlockedPathIsSplitAcrossPrefixAndPath(t *testing.T) {
	// Bypass: "grafana.db" (default blocklist) is split so that neither field alone triggers
	// the check — only the concatenated PathPrefix+Path does.
	ds := sqliteDatasource{pluginConfig{
		Path:       "ana.db",
		PathPrefix: "file:/var/lib/graf",
	}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "path contains blocked term from GF_PLUGIN_BLOCK_LIST") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}
}

func TestCheckHealthShouldFailWhenPathHasMalformedEncoding(t *testing.T) {
	ds := sqliteDatasource{pluginConfig{
		Path:       "/fixtures/g%72afana.db#%zz",
		PathPrefix: "file:",
	}}
	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}
	if result.Status != backend.HealthStatusError || !strings.Contains(result.Message, `invalid URL escape "%zz"`) {
		t.Fatalf("Expected invalid URL encoding error, got %+v", result)
	}
}

func TestCheckHealth_AttachLimitAboveZero_Disallowed(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	dbPath := filepath.Join(dir, "my.db")
	db, _ := sql.Open("sqlite", dbPath)
	_, _ = db.Exec("CREATE TABLE test(id int);")
	_ = db.Close()

	attachLimit := int64(1)
	ds := sqliteDatasource{pluginConfig{Path: dbPath, PathPrefix: "file:", AttachLimit: &attachLimit}}

	// Ensure env variable is not set
	originalValue := os.Getenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO")
	defer func() {
		if originalValue == "" {
			_ = os.Unsetenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO")
		} else {
			_ = os.Setenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO", originalValue)
		}
	}()
	_ = os.Unsetenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO")

	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}
	if result.Status != backend.HealthStatusError {
		t.Errorf("Expected HealthStatusError, but got - %s", result.Status)
	}
	if !strings.Contains(result.Message, "An 'attach limit' above 0 is not allowed") {
		t.Errorf("Unexpected error message: %s", result.Message)
	}
}

func TestCheckHealth_AttachLimitAboveZero_Allowed(t *testing.T) {
	dir, _ := os.MkdirTemp("", "test-check-db")
	defer func() { _ = os.RemoveAll(dir) }()
	dbPath := filepath.Join(dir, "my.db")
	db, _ := sql.Open("sqlite", dbPath)
	_, _ = db.Exec("CREATE TABLE test(id int);")
	_ = db.Close()

	attachLimit := int64(1)
	ds := sqliteDatasource{pluginConfig{Path: dbPath, PathPrefix: "file:", AttachLimit: &attachLimit}}

	// Set env variable to allow attach limit above zero
	originalValue := os.Getenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO")
	defer func() {
		if originalValue == "" {
			_ = os.Unsetenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO")
		} else {
			_ = os.Setenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO", originalValue)
		}
	}()
	_ = os.Setenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO", "true")

	result, err := ds.CheckHealth(ctx, nil)
	if err != nil {
		t.Errorf("Unexpected error - %s", err)
	}
	if result.Status != backend.HealthStatusOk {
		t.Errorf("Expected HealthStatusOk, but got - %s", result.Status)
	}
}
