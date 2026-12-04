package card

import (
	"encoding/json"
	"fmt"
	"slices"
)

// CSVHeader returns the CSV columns used to export and import cards: the item
// path, every card field and the attached files.
func CSVHeader() []string {
	return append(append([]string{"path"}, (Card{}).Fields()...), "files")
}

// CSVRecord returns the card as a CSV row in CSVHeader order. Attached files
// are encoded as a JSON array with their base64 content.
func (c Card) CSVRecord(path string) ([]string, error) {
	record := []string{path}

	for _, field := range c.Fields() {
		record = append(record, c.GetValue(field))
	}

	files := ""
	if len(c.Files) > 0 {
		out, err := json.Marshal(c.Files)
		if err != nil {
			return nil, err
		}
		files = string(out)
	}

	return append(record, files), nil
}

// CheckCSVHeader returns an error if the header has no path column or has a
// column that is not in CSVHeader.
func CheckCSVHeader(header []string) error {
	if !slices.Contains(header, "path") {
		return fmt.Errorf("The CSV must have a path column.")
	}

	for _, column := range header {
		if !slices.Contains(CSVHeader(), column) {
			return fmt.Errorf("Unknown column: %s", column)
		}
	}

	return nil
}

// FromCSVRecord builds a card and its item path from a CSV row whose columns
// are named by header.
func FromCSVRecord(header, record []string) (c Card, path string, err error) {
	for i, column := range header {
		switch column {
		case "path":
			path = record[i]
		case "files":
			if record[i] == "" {
				continue
			}
			if err = json.Unmarshal([]byte(record[i]), &c.Files); err != nil {
				return c, path, fmt.Errorf("Invalid files column: %w", err)
			}
		default:
			c.SetValue(column, record[i])
		}
	}

	return c, path, nil
}
