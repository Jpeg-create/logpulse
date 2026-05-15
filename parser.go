package main

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var logPattern = regexp.MustCompile(
	`(\S+) - - \[(.+?)\] "(\S+) (\S+) HTTP/\S+" (\d+) (\d+)`,
)

func parseLine(line string) (LogEntry, error) {
	matches := logPattern.FindStringSubmatch(line)

	if matches == nil {
		return LogEntry{}, fmt.Errorf("line did not match log format: %s", line)
	}

	statusCode, err := strconv.Atoi(matches[5])
	if err != nil {
		return LogEntry{}, fmt.Errorf("invalid status code: %s", matches[5])
	}

	duration, err := strconv.Atoi(matches[6])
	if err != nil {
		return LogEntry{}, fmt.Errorf("invalid duration: %s", matches[6])
	}

	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[2])
	if err != nil {
		return LogEntry{}, fmt.Errorf("invalid timestamp: %s", matches[2])
	}

	return LogEntry{
		IP:         matches[1],
		Timestamp:  timestamp,
		Method:     matches[3],
		Path:       matches[4],
		StatusCode: statusCode,
		Duration:   duration,
	}, nil
}