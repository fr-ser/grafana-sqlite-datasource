package plugin

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// macroStartRegex matches the start of a macro call up to its opening parenthesis, e.g. "$__name(".
// The arguments are parsed by parseMacroArguments, as they can contain parentheses themselves.
var macroStartRegex = regexp.MustCompile(`\$__([_a-zA-Z0-9]+)\(`)

// parseMacroArguments parses the comma separated arguments of a macro, starting right after its
// opening parenthesis. Commas and parentheses inside nested parentheses or quotes ('...', "...",
// `...`, [...]) do not end an argument. It returns the arguments without surrounding whitespace and the
// index right after the closing parenthesis, or ok == false if the parenthesis is not closed.
func parseMacroArguments(query string, start int) (arguments []string, end int, ok bool) {
	depth := 0
	argumentStart := start

	for i := start; i < len(query); i++ {
		switch char := query[i]; char {
		case '\'', '"', '`', '[':
			closing := char
			if char == '[' {
				closing = ']'
			}
			// skip to the closing quote (a doubled quote is an escaped quote and is skipped as well)
			closingIndex := strings.IndexByte(query[i+1:], closing)
			if closingIndex == -1 {
				return nil, 0, false
			}
			i += closingIndex + 1
		case '(':
			depth++
		case ')':
			if depth == 0 {
				arguments = append(arguments, strings.TrimSpace(query[argumentStart:i]))
				return arguments, i + 1, true
			}
			depth--
		case ',':
			if depth == 0 {
				arguments = append(arguments, strings.TrimSpace(query[argumentStart:i]))
				argumentStart = i + 1
			}
		}
	}

	return nil, 0, false
}

func applyMacros(queryConfig *queryConfigStruct) error {
	query := queryConfig.FinalQuery
	var newQuery strings.Builder
	lastReplacedIndex := 0
	searchIndex := 0

	for {
		match := macroStartRegex.FindStringSubmatchIndex(query[searchIndex:])
		if match == nil {
			break
		}
		macroStart := searchIndex + match[0]
		argumentsStart := searchIndex + match[1]
		macroName := query[searchIndex+match[2] : searchIndex+match[3]]

		if macroName != "unixEpochGroupSeconds" {
			// not a macro of this plugin, keep it as it is
			searchIndex = argumentsStart
			continue
		}

		arguments, macroEnd, ok := parseMacroArguments(query, argumentsStart)
		if !ok {
			return fmt.Errorf("missing closing parenthesis for the macro %s", macroName)
		}

		replacedString, err := unixEpochGroupSeconds(queryConfig, arguments)
		if err != nil {
			return err
		}

		newQuery.WriteString(query[lastReplacedIndex:macroStart])
		newQuery.WriteString(replacedString)
		lastReplacedIndex = macroEnd
		searchIndex = macroEnd
	}

	newQuery.WriteString(query[lastReplacedIndex:])
	queryConfig.FinalQuery = newQuery.String()

	return nil
}

func unixEpochGroupSeconds(queryConfig *queryConfigStruct, arguments []string) (string, error) {
	if len(arguments) < 2 || len(arguments) > 3 {
		return "", fmt.Errorf(
			"unsupported number of arguments (%d) for unixEpochGroupSeconds", len(arguments),
		)
	}
	var err error
	queryConfig.FillInterval, err = strconv.Atoi(arguments[1])
	if err != nil {
		log.DefaultLogger.Error(
			"Could not convert grouping interval to an integer",
			"macro",
			"unixEpochGroupSeconds",
			"err",
			err,
		)
		return "", fmt.Errorf(
			"could not convert '%s' to an integer grouping interval", arguments[1],
		)
	}
	if queryConfig.FillInterval <= 0 {
		return "", fmt.Errorf(
			"the grouping interval of unixEpochGroupSeconds must be a positive number of seconds, got %d",
			queryConfig.FillInterval,
		)
	}

	// the gap filling value
	if len(arguments) == 3 {
		if strings.ToLower(arguments[2]) != "null" {
			return "", fmt.Errorf("unsupported gap filling value of: `%s`", arguments[2])
		}
		queryConfig.ShouldFillValues = true
	}

	return fmt.Sprintf(
		"cast((%s / %d) as int) * %d",
		arguments[0],
		queryConfig.FillInterval,
		queryConfig.FillInterval,
	), nil
}
