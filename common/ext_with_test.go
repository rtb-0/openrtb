package common_test

import (
	"testing"

	"github.com/rtb-0/openrtb/common"
)

func TestExtWith(t *testing.T) {
	tests := []struct {
		name   string
		ext    common.Ext
		fields map[string]any
		want   string
	}{
		{"empty", nil, map[string]any{"type": "pop"}, `{"type":"pop"}`},
		{"null", common.Ext("null"), map[string]any{"a": 1}, `{"a":1}`},
		{"keeps other keys raw", common.Ext(`{"b":{"x":1.50},"a":0}`), map[string]any{"a": 2}, `{"a":2,"b":{"x":1.50}}`},
		{"nil removes", common.Ext(`{"a":1,"b":2}`), map[string]any{"a": nil}, `{"b":2}`},
		{"all removed is empty", common.Ext(`{"a":1}`), map[string]any{"a": nil}, ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.ext.With(tt.fields)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestExtWithNotObject(t *testing.T) {
	ext := common.Ext(`[1,2]`)
	got, err := ext.With(map[string]any{"a": 1})
	if err == nil {
		t.Fatal("want error for array ext")
	}
	if string(got) != `[1,2]` {
		t.Fatalf("ext changed on error: %s", got)
	}
}
