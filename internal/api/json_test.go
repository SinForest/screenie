package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"example.com/todo/screenie/internal/api"
)

func TestRectDecode(t *testing.T) {
	tcs := []struct {
		name    string
		inp     []byte
		want    api.Rect
		wantErr string
	}{
		{
			name: "string",
			inp:  []byte(`"12x34"`),
			want: api.Rect{12, 34},
		}, {
			name: "json",
			inp:  []byte(`{"x":7,"y":9}`),
			want: api.Rect{7, 9},
		},
		//TODO: add failure tests
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			var got api.Rect
			err := json.Unmarshal(tc.inp, &got)
			if err != nil {
				if tc.wantErr == "" {
					t.Errorf("did not want error, got %q", err)
				}
				if strings.Contains(err.Error(), tc.wantErr) {
					return
				}
				t.Errorf("wanted error to contain %q, got %q", tc.wantErr, err)
			}
			if tc.wantErr != "" {
				t.Errorf("did not get error, wanted %q", tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
