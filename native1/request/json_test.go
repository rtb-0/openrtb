package request

import (
	"encoding/json"
	"testing"

	"github.com/rtb-0/openrtb/common"
)

func TestRequestWrappedRoundTrip(t *testing.T) {
	plain := Request{Ver: "1.2", Assets: []Asset{{ID: 1, Title: &Title{Len: 25}}}}
	data, err := json.Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ver":"1.2","assets":[{"id":1,"title":{"len":25}}]}`; string(data) != want {
		t.Fatalf("plain = %s, want %s", data, want)
	}

	wrapped := plain
	wrapped.Wrapped = true
	data, err = json.Marshal(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"native":{"ver":"1.2","assets":[{"id":1,"title":{"len":25}}]}}`; string(data) != want {
		t.Fatalf("wrapped = %s, want %s", data, want)
	}

	var back Request
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !back.Wrapped || back.Ver != "1.2" || len(back.Assets) != 1 {
		t.Fatalf("decoded wrapped = %+v", back)
	}

	var flat Request
	if err := json.Unmarshal([]byte(`{"ver":"1.2","assets":[]}`), &flat); err != nil {
		t.Fatal(err)
	}
	if flat.Wrapped {
		t.Fatal("plain input must not set Wrapped")
	}
}

func TestRequestWrappedInsideStringEncoded(t *testing.T) {
	enc := common.Encode(Request{Ver: "1.1", Assets: []Asset{}, Wrapped: true})
	data, err := json.Marshal(enc)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"{\"native\":{\"ver\":\"1.1\",\"assets\":[]}}"`; string(data) != want {
		t.Fatalf("encoded = %s, want %s", data, want)
	}
	var back common.StringEncoded[Request]
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !back.Value.Wrapped || back.Value.Ver != "1.1" {
		t.Fatalf("decoded = %+v", back.Value)
	}
}
