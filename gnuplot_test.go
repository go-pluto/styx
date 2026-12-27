package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGnuplotSeparator(t *testing.T) {
	var buf bytes.Buffer
	results := []Result{
		{Metric: "foo", Values: map[string]string{"1502749393": "42"}},
		{Metric: "bar", Values: map[string]string{"1502749393": "7"}},
	}
	assert.NoError(t, writeGnuplot(&buf, results))
	assert.Contains(t, buf.String(), "set datafile separator ';'\n")
	assert.Contains(t, buf.String(), "$DATA << EOD\n1502749393;42;7\nEOD\n")
}
