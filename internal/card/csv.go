package card

import (
	"encoding/json"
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
