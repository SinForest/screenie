package config_test

import (
	"encoding/json"
	"strings"
	"testing"

	"example.com/todo/screenie/internal/config"
	"github.com/google/go-cmp/cmp"
)

func TestPoint(t *testing.T) {
	tcs := []struct {
		name          string
		encoded       []byte
		decoded       config.Point
		wantDecodeErr string
	}{
		{
			name:    "string",
			encoded: []byte(`"12x34"`),
			decoded: config.Point{12, 34, true},
		}, {
			name:    "json",
			encoded: []byte(`{"x":7,"y":9}`),
			decoded: config.Point{7, 9, false},
		},
		//TODO: add failure tests
	}

	for _, tc := range tcs {
		t.Run(tc.name+"/decode", func(t *testing.T) {
			var got config.Point
			err := json.Unmarshal(tc.encoded, &got)
			if err != nil {
				if tc.wantDecodeErr == "" {
					t.Errorf("did not decoded error, got %q", err)
				}
				if strings.Contains(err.Error(), tc.wantDecodeErr) {
					return
				}
				t.Errorf("wanted error to contain %q, got %q", tc.wantDecodeErr, err)
			}
			if tc.wantDecodeErr != "" {
				t.Errorf("did not get error, wanted %q", tc.wantDecodeErr)
			}
			if diff := cmp.Diff(tc.decoded, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
		t.Run(tc.name+"/encode", func(t *testing.T) {
			got, err := json.Marshal(tc.decoded)
			if err != nil {
				t.Fatalf("failed to marshal json: %v", err)
			}
			if diff := cmp.Diff(tc.encoded, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
