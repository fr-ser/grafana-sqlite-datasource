package plugin

import (
	"net/url"
	"regexp"
	"strings"
)

// sqliteURIPathEscaper escapes the characters SQLite treats specially in the path of a "file:" URI.
var sqliteURIPathEscaper = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

// queryOnlyPragmaRegex matches the value of a "_pragma" path option setting query_only,
// e.g. "query_only(1)", "query_only = on" or "main.query_only(false)".
var queryOnlyPragmaRegex = regexp.MustCompile(
	`(?i)^\s*(?:[a-z_][a-z0-9_]*\s*\.\s*)?query_only\s*(?:\(\s*([^)]*?)\s*\)|=\s*(.*?))\s*;?\s*$`,
)

// appendDSNParams appends URI query parameters to a DSN, with "&" when it already has a query.
func appendDSNParams(dsn string, params string) string {
	if params == "" {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&" + params
	}
	return dsn + "?" + params
}

// fileURI returns a "file:" URI (without query parameters) for the database at pathPrefix+path.
func fileURI(pathPrefix string, path string) string {
	fullPath := pathPrefix + path
	if !strings.HasPrefix(fullPath, "file:") {
		// a plain file name, which has to be escaped to become the path of a "file:" URI.
		// For absolute paths an empty authority ("file://") keeps a path starting with "//"
		// from becoming the authority.
		uri := "file:"
		if strings.HasPrefix(fullPath, "/") {
			uri = "file://"
		}
		return uri + sqliteURIPathEscaper.Replace(fullPath)
	}
	// fullPath is already a "file:" URI. SQLite ignores the fragment, which would also hide
	// the query parameters appended to it.
	fullPath, _, _ = strings.Cut(fullPath, "#")
	return fullPath
}

// readOnlyDSN returns a DSN that opens the same file as pathPrefix+path, but read-only.
// SQLite applies the last mode parameter, so mode=ro wins over one in path.
func readOnlyDSN(pathPrefix string, path string) string {
	return appendDSNParams(fileURI(pathPrefix, path), "mode=ro")
}

func isTruthySQLiteBoolean(value string) bool {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(value), `'"`)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// queryOnlyEnabled reports whether the path options turn on SQLite's query_only pragma, applying
// them in the order of the SQLite driver: the "_pragma" values, then "_query_only".
// Options that cannot be parsed count as enabled (the driver refuses to open them anyway).
func queryOnlyEnabled(pathOptions string) bool {
	params, err := url.ParseQuery(pathOptions)
	if err != nil {
		return true
	}

	enabled := false
	for _, pragma := range params["_pragma"] {
		if match := queryOnlyPragmaRegex.FindStringSubmatch(pragma); match != nil {
			enabled = isTruthySQLiteBoolean(match[1] + match[2])
		}
	}
	if values, ok := params["_query_only"]; ok && len(values) > 0 {
		enabled = isTruthySQLiteBoolean(values[0])
	}
	return enabled
}

// buildDSN returns the DSN to open the database at pathPrefix+path with the path options.
//
// When the path options turn on query_only, the database is also opened read-only (mode=ro):
// query_only is a pragma that any statement of a query can turn off again
// (e.g. "PRAGMA query_only=0; DELETE FROM ..."), a read-only connection cannot be made writable.
func buildDSN(pathPrefix string, path string, pathOptions string) string {
	if !queryOnlyEnabled(pathOptions) {
		return appendDSNParams(pathPrefix+path, pathOptions)
	}
	return appendDSNParams(appendDSNParams(fileURI(pathPrefix, path), pathOptions), "mode=ro")
}
