package interstitial_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/rtb-0/openrtb/adm/interstitial"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		adm  string
		want interstitial.Ad
	}{
		{
			name: "iframe",
			adm:  `<?xml version="1.0" encoding="ISO-8859-1"?><ad><iframeAd><url><![CDATA[https://example.com/iframe]]></url></iframeAd></ad>`,
			want: interstitial.Ad{Kind: interstitial.KindIFrame, URL: "https://example.com/iframe"},
		},
		{
			name: "image",
			adm:  `<ad><imageAd><clickUrl><![CDATA[https://example.com/click]]></clickUrl><imgUrl><![CDATA[https://cdn.example.com/a.webp]]></imgUrl></imageAd></ad>`,
			want: interstitial.Ad{Kind: interstitial.KindImage, ClickURL: "https://example.com/click", ImageURL: "https://cdn.example.com/a.webp"},
		},
		{
			name: "popunder",
			adm:  `<ad><popunderAd><url> https://example.com/pop </url></popunderAd></ad>`,
			want: interstitial.Ad{Kind: interstitial.KindPopunder, URL: "https://example.com/pop"},
		},
		{
			name: "latin-1 declaration keeps unicode text",
			adm:  `<?xml version="1.0" encoding="ISO-8859-1"?><ad><iframeAd><url>https://example.com/café</url></iframeAd></ad>`,
			want: interstitial.Ad{Kind: interstitial.KindIFrame, URL: "https://example.com/café"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := interstitial.Parse(tt.adm)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Raw = tt.adm
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := interstitial.Parse(`<ad><imageAd></imageAd></ad>`); !errors.Is(err, interstitial.ErrEmpty) {
		t.Fatalf("err = %v, want ErrEmpty", err)
	}
	if _, err := interstitial.Parse(`not xml`); err == nil {
		t.Fatal("want error for invalid xml")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	adm := `<ad><iframeAd><url>https://example.com/x?a=1&amp;b=2</url></iframeAd></ad>`
	data, _ := json.Marshal(adm)
	var ad interstitial.Ad
	if err := json.Unmarshal(data, &ad); err != nil {
		t.Fatal(err)
	}
	if ad.URL != "https://example.com/x?a=1&b=2" {
		t.Fatalf("url %q", ad.URL)
	}
	out, err := json.Marshal(ad)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(data) {
		t.Fatalf("round trip %s, want %s", out, data)
	}
}

func TestIsInterstitial(t *testing.T) {
	if !interstitial.IsInterstitial(`<ad><imageAd/></ad>`) {
		t.Fatal("imageAd not detected")
	}
	if interstitial.IsInterstitial(`<VAST version="4.0"></VAST>`) {
		t.Fatal("VAST detected as interstitial")
	}
}
