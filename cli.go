package main

import (
	"flag"
	"fmt"
	"os"
)

// Config holds all the CLI options the user passes in
type Config struct {
	Filename       string
	AlertThreshold int
	ErrorsOnly     bool
}

func parseConfig() Config {
	filename := flag.String(
		"file",
		"sample.log",
		"path to the log file to monitor",
	)

	alertThreshold := flag.Int(
		"alert-threshold",
		5,
		"number of errors that triggers an alert",
	)

	errorsOnly := flag.Bool(
		"errors-only",
		false,
		"only display requests with error status codes",
	)

	// this must be called after defining flags and before reading them
	flag.Parse()

	// validate that the file exists
	if _, err := os.Stat(*filename); os.IsNotExist(err) {
		fmt.Printf("Error: file '%s' does not exist\n", *filename)
		os.Exit(1)
	}

	return Config{
		Filename:       *filename,
		AlertThreshold: *alertThreshold,
		ErrorsOnly:     *errorsOnly,
	}
}