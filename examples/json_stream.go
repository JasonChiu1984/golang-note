package main

import (
	"encoding/json"
	"fmt"
	"io"
)

type trendRow struct {
	Tag  string `json:"tag"`
	Flow int    `json:"flow"`
}

func walkTrendArray(r io.Reader, visit func(trendRow) error) error {
	dec := json.NewDecoder(r)
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('[') {
		return fmt.Errorf("expected a JSON array")
	}
	for dec.More() {
		var row trendRow
		if err := dec.Decode(&row); err != nil {
			return err
		}
		if err := visit(row); err != nil {
			return err
		}
	}
	tok, err = dec.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim(']') {
		return fmt.Errorf("expected end of JSON array")
	}
	if _, err := dec.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return fmt.Errorf("unexpected data after the JSON array")
	}
	return nil
}
