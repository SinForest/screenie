package config

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type StringOrObjectDecoder[P any] interface {
	DecodeFromString(s string) error
	DecodeFromPlain(p P) error
}

func UnmarshalStringOrObject[P any, D StringOrObjectDecoder[P]](data []byte, dst D) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return fmt.Errorf("empty JSON")
	}

	switch data[0] {
	case '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		return dst.DecodeFromString(s)

	case '{':
		var p P
		if err := json.Unmarshal(data, &p); err != nil {
			return err
		}
		return dst.DecodeFromPlain(p)

	case 'n':
		if bytes.Equal(data, []byte("null")) {
			return nil
		}
		fallthrough

	default:
		return fmt.Errorf("unsupported JSON value: %s", string(data))
	}
}
