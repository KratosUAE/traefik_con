package parser

import (
	"fmt"
	"regexp"
	"strconv"
)

// clfRegex matches CLF (Common Log Format) lines.
// Groups: [1]=client IP, [2]=method, [3]=path, [4]=status code.
var clfRegex = regexp.MustCompile(`^(\S+) .* "(\w+) (\S+) .*" (\d+)`)

// ParseCLF parses a CLF-formatted Traefik access log line.
func ParseCLF(line []byte) (*AccessLog, error) {
	matches := clfRegex.FindSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("parser: line does not match CLF format")
	}

	status, err := strconv.Atoi(string(matches[4]))
	if err != nil {
		return nil, fmt.Errorf("parser: invalid status code: %w", err)
	}

	return &AccessLog{
		ClientHost:       string(matches[1]),
		RequestMethod:    string(matches[2]),
		RequestPath:      string(matches[3]),
		DownstreamStatus: status,
	}, nil
}
