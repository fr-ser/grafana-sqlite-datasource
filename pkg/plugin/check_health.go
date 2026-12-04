package plugin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// sqliteURIPathEscaper escapes the characters SQLite treats specially in the path of a "file:" URI.
var sqliteURIPathEscaper = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

// readOnlyDSN returns a DSN that opens the same file as pathPrefix+path, but read-only.
func readOnlyDSN(pathPrefix string, path string) string {
	if pathPrefix == "" {
		// a plain file name, which has to be escaped to become the path of a "file:" URI.
		// For absolute paths an empty authority ("file://") keeps a path starting with "//"
		// from becoming the authority.
		uri := "file:"
		if strings.HasPrefix(path, "/") {
			uri = "file://"
		}
		return uri + sqliteURIPathEscaper.Replace(path) + "?mode=ro"
	}
	// path is already (part of) a "file:" URI. SQLite ignores the fragment, which would also hide
	// the mode parameter, and applies the last mode parameter, so mode=ro wins over one in path.
	path, _, _ = strings.Cut(path, "#")
	if strings.Contains(path, "?") {
		return pathPrefix + path + "&mode=ro"
	}
	return pathPrefix + path + "?mode=ro"
}

// checkFileExists checks that pathPrefix+path is a readable file by opening it read-only with
// SQLite (mode=ro). Unlike the default mode (rwc), this does not create a missing file.
// SQLite does the check instead of the os package, as Grafana's plugin validator does not
// allow plugins to access the file system directly.
func checkFileExists(pathPrefix string, path string) (resultErr error) {
	db, err := sql.Open("sqlite", readOnlyDSN(pathPrefix, path))
	if err != nil {
		return fmt.Errorf("error opening %s%s: %v", pathPrefix, path, err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("error closing database file: %v", err))
		}
	}()

	// Ping opens the file and runs "select 1", which does not read the database itself.
	// Any error fails the check: continuing would open the path with mode rwc, which creates a
	// missing file.
	err = db.Ping()
	var sqliteErr *sqlite.Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqlite3.SQLITE_CANTOPEN:
		return fmt.Errorf("no file exists at the file path or it cannot be opened: %v", err)
	case errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqlite3.SQLITE_IOERR:
		return fmt.Errorf("the file at the file path cannot be read, it may be a directory: %v", err)
	default:
		return fmt.Errorf("error opening the file at the file path read-only: %v", err)
	}
}

func checkDB(pathPrefix string, path string, options string) (resultErr error) {
	blocked, err := IsPathBlocked(pathPrefix + path)
	if err != nil {
		return err
	}
	if blocked {
		return fmt.Errorf("path contains blocked term from GF_PLUGIN_BLOCK_LIST")
	}

	if pathPrefix == "file:" || pathPrefix == "" {
		if err := checkFileExists(pathPrefix, path); err != nil {
			return err
		}
	}

	db, err := sql.Open("sqlite", pathPrefix+path+"?"+options)
	if err != nil {
		return fmt.Errorf("error opening %s%s: %v", pathPrefix, path, err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("error closing database file: %v", err))
		}
	}()

	_, err = db.Exec("pragma schema_version;")
	if err != nil {
		errMsg := fmt.Sprintf("error checking for valid SQLite file: %v", err)
		if strings.Contains(err.Error(), "readonly") {
			errMsg += ". Hint: if the database is in WAL mode, SQLite requires write access" +
				" to the directory to manage the shared memory (-shm) file, even for read-only" +
				" connections. See the FAQ for solutions: https://github.com/fr-ser/grafana-sqlite-datasource/blob/main/docs/faq.md#i-want-to-open-a-read-only-database-and-get-errors"
		}
		return errors.New(errMsg)
	}

	return nil
}

// CheckHealth handles health checks sent from Grafana to the plugin.
// The main use case for these health checks is the test button on the
// datasource configuration page which allows users to verify that
// a datasource is working as expected.
func (ds *sqliteDatasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (
	*backend.CheckHealthResult, error,
) {
	err := checkDB(ds.pluginConfig.PathPrefix, ds.pluginConfig.Path, ds.pluginConfig.PathOptions)
	if err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: fmt.Sprintf("error checking db: %s", err),
		}, nil
	}

	if ds.pluginConfig.AttachLimit != nil && *ds.pluginConfig.AttachLimit > 0 {
		if os.Getenv("GF_PLUGIN_UNSAFE_ALLOW_ATTACH_LIMIT_ABOVE_ZERO") != "true" {
			return &backend.CheckHealthResult{
				Status:  backend.HealthStatusError,
				Message: "An 'attach limit' above 0 is not allowed without setting 'unsafe_allow_attach_limit_above_zero' in the plugin configuration",
			}, nil
		}
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: "Data source is working",
	}, nil
}
