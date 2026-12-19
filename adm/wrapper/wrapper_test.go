package wrapper_test

import (
	"encoding/json"
	"testing"

	"github.com/rtb-0/openrtb/adm/interstitial"
	"github.com/rtb-0/openrtb/adm/wrapper"
)

func TestInterstitialKinds(t *testing.T) {
	tests := []struct {
		adm  string
		kind wrapper.Kind
	}{
		{`<ad><iframeAd><url>https://example.com/i</url></iframeAd></ad>`, wrapper.KindInterstitial},
		{`<ad><imageAd><clickUrl>https://example.com/c</clickUrl><imgUrl>https://example.com/i.png</imgUrl></imageAd></ad>`, wrapper.KindInterstitial},
		{`<ad><popunderAd><url>https://example.com/p</url></popunderAd></ad>`, wrapper.KindPopunder},
	}
	for _, tt := range tests {
		data, _ := json.Marshal(tt.adm)
		var m wrapper.Markup
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		if m.Kind != tt.kind {
			t.Fatalf("%s: kind %d, want %d", tt.adm, m.Kind, tt.kind)
		}
		if tt.kind == wrapper.KindInterstitial && (m.Interstitial == nil || m.Interstitial.Kind == interstitial.KindUnknown) {
			t.Fatalf("%s: interstitial not parsed", tt.adm)
		}
		out, _ := json.Marshal(m)
		if string(out) != string(data) {
			t.Fatalf("round trip %s, want %s", out, data)
		}
	}
}
