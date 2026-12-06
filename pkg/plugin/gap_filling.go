package plugin

import (
	"fmt"
	"time"
)

// maxGapFilledRows limits the rows of a gap filled result. A small interval over a long time range
// would otherwise create (practically) unlimited rows from a few rows of the database.
const maxGapFilledRows = 1_000_000

func fillGaps(columns []*sqlColumn, queryConfig *queryConfigStruct) error {
	if queryConfig.FillValuesTimeColumnIndex == -1 {
		return fmt.Errorf("no time column found to use for gap filling")
	}
	if queryConfig.FillInterval <= 0 {
		return fmt.Errorf("the gap filling interval must be positive, got %d", queryConfig.FillInterval)
	}

	timeColumn := columns[queryConfig.FillValuesTimeColumnIndex].TimeData
	if len(timeColumn) < 2 {
		// gaps cannot be filled. This a not an error but a noop
		return nil
	}
	if timeColumn[0] == nil {
		return fmt.Errorf("received NULL value in time column")
	}

	gapFilledColumns := make([]*sqlColumn, len(columns))
	for idx, column := range columns {
		gapFilledColumns[idx] = &sqlColumn{Name: column.Name, Type: column.Type}
	}

	interval := time.Second * time.Duration(queryConfig.FillInterval)
	rowCount := 0

	for idx, timeCell := range timeColumn {
		if timeCell == nil {
			return fmt.Errorf("received NULL value in time column")
		}
		if idx > 0 {
			previousTime := *timeColumn[idx-1]
			if previousTime.After(*timeCell) {
				return fmt.Errorf(
					"received unordered time value. The time column needs to be sorted ascending",
				)
			}

			for gapTime := previousTime.Add(interval); gapTime.Before(*timeCell); gapTime = gapTime.Add(interval) {
				if rowCount >= maxGapFilledRows {
					return fmt.Errorf(
						"gap filling would create more than %d rows, use a larger interval or a smaller time range",
						maxGapFilledRows,
					)
				}
				addGapToColumns(gapTime, gapFilledColumns, queryConfig.FillValuesTimeColumnIndex)
				rowCount++
			}
		}

		addValueToColumns(idx, gapFilledColumns, columns)
		rowCount++
	}

	copy(columns, gapFilledColumns)
	return nil
}

// addGapToColumns adds a row with the time of the gap in the time column and NULL in all others
func addGapToColumns(fillTime time.Time, newColumns []*sqlColumn, timeColumnIndex int) {
	for columnIndex, column := range newColumns {
		if columnIndex == timeColumnIndex {
			column.TimeData = append(column.TimeData, &fillTime)
			continue
		}

		switch column.Type {
		case "TIME":
			column.TimeData = append(column.TimeData, nil)
		case "INTEGER":
			column.IntData = append(column.IntData, nil)
		case "FLOAT":
			column.FloatData = append(column.FloatData, nil)
		case "STRING":
			column.StringData = append(column.StringData, nil)
		default:
			// a column with only NULL values has no type yet and fills all data lists
			column.TimeData = append(column.TimeData, nil)
			column.IntData = append(column.IntData, nil)
			column.FloatData = append(column.FloatData, nil)
			column.StringData = append(column.StringData, nil)
		}
	}
}

// addValueToColumns adds the row at rowIndex of the original columns to the new columns
func addValueToColumns(rowIndex int, newColumns []*sqlColumn, originalColumns []*sqlColumn) {
	for columnIndex, original := range originalColumns {
		column := newColumns[columnIndex]

		switch column.Type {
		case "TIME":
			column.TimeData = append(column.TimeData, original.TimeData[rowIndex])
		case "INTEGER":
			column.IntData = append(column.IntData, original.IntData[rowIndex])
		case "FLOAT":
			column.FloatData = append(column.FloatData, original.FloatData[rowIndex])
		case "STRING":
			column.StringData = append(column.StringData, original.StringData[rowIndex])
		default:
			column.TimeData = append(column.TimeData, nil)
			column.IntData = append(column.IntData, nil)
			column.FloatData = append(column.FloatData, nil)
			column.StringData = append(column.StringData, nil)
		}
	}
}
