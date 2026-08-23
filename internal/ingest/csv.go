package ingest

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"
)

func ReadCSV(r io.Reader) ([]Input, error) {
	cr := csv.NewReader(r)
	var out []Input
	first := true
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if first && len(row) > 0 && strings.HasPrefix(row[0], "\ufeff") {
			row[0] = strings.TrimPrefix(row[0], "\ufeff")
		}
		first = false
		if len(row) != 5 {
			return nil, io.ErrUnexpectedEOF
		}
		t, e := time.Parse(time.RFC3339, strings.TrimSpace(row[2]))
		if e != nil {
			return nil, e
		}
		c, e := strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		if e != nil {
			return nil, e
		}
		d, e := strconv.Atoi(strings.TrimSpace(row[4]))
		if e != nil {
			return nil, e
		}
		out = append(out, Input{Site: row[0], Species: row[1], ObservedAt: t, Confidence: c, DurationSeconds: d})
	}
	return out, nil
}
