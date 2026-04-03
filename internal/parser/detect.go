package parser

import "encoding/json"

// DetectAndParse tries JSON parsing first, falling back to CLF.
func DetectAndParse(line []byte) (*AccessLog, error) {
	log, err := ParseJSON(line)
	if err == nil {
		return log, nil
	}
	return ParseCLF(line)
}

// NewParser detects the log format from the first line and returns
// the matching ParseFunc for all subsequent lines.
func NewParser(firstLine []byte) ParseFunc {
	var probe json.RawMessage
	if json.Unmarshal(firstLine, &probe) == nil {
		return ParseJSON
	}
	return ParseCLF
}
