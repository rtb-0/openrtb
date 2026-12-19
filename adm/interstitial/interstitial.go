// Package interstitial parses the interstitial XML some exchanges put in adm:
//
//	<ad><iframeAd><url><![CDATA[https://example.com/page]]></url></iframeAd></ad>
//	<ad><imageAd><clickUrl>…</clickUrl><imgUrl>…</imgUrl></imageAd></ad>
//	<ad><popunderAd><url>…</url></popunderAd></ad>
//
// The popunder form is also read by package popunder; this package reads all three.
package interstitial

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"strings"

	"github.com/rtb-0/openrtb/common"
	"github.com/rtb-0/openrtb/errs"
)

// Kind is the interstitial variant.
type Kind uint8

const (
	KindUnknown Kind = iota
	KindIFrame
	KindImage
	KindPopunder
)

// ErrEmpty is returned when the document has no URL in any variant.
var ErrEmpty = errs.Err("interstitial: no url")

// Ad is one interstitial document.
// Raw is the adm text that produced it, and marshal writes Raw back unchanged.
type Ad struct {
	Kind     Kind
	URL      string // page URL for iframe and popunder
	ClickURL string // click target for image
	ImageURL string // image for image
	Raw      string
}

type xmlAd struct {
	XMLName  xml.Name `xml:"ad"`
	IFrame   string   `xml:"iframeAd>url"`
	Popunder string   `xml:"popunderAd>url"`
	Click    string   `xml:"imageAd>clickUrl"`
	Image    string   `xml:"imageAd>imgUrl"`
}

// IsInterstitial reports whether the markup looks like an interstitial document.
func IsInterstitial(markup string) bool {
	return strings.Contains(markup, "<ad") &&
		(strings.Contains(markup, "iframeAd") || strings.Contains(markup, "imageAd") || strings.Contains(markup, "popunderAd"))
}

// Parse reads an interstitial XML document.
// The text is already Unicode (it came from a JSON string), so a declared
// encoding such as ISO-8859-1 is not applied again.
// Iframe wins over popunder, which wins over image, as in the ad server.
func Parse(markup string) (Ad, error) {
	text := strings.TrimSpace(markup)
	dec := xml.NewDecoder(strings.NewReader(text))
	dec.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) {
		return input, nil
	}
	var doc xmlAd
	if err := dec.Decode(&doc); err != nil {
		return Ad{Raw: text}, err
	}
	ad := Ad{Raw: text}
	switch {
	case strings.TrimSpace(doc.IFrame) != "":
		ad.Kind, ad.URL = KindIFrame, strings.TrimSpace(doc.IFrame)
	case strings.TrimSpace(doc.Popunder) != "":
		ad.Kind, ad.URL = KindPopunder, strings.TrimSpace(doc.Popunder)
	case strings.TrimSpace(doc.Click) != "" || strings.TrimSpace(doc.Image) != "":
		ad.Kind = KindImage
		ad.ClickURL = strings.TrimSpace(doc.Click)
		ad.ImageURL = strings.TrimSpace(doc.Image)
	default:
		return ad, ErrEmpty
	}
	return ad, nil
}

// UnmarshalJSON reads a JSON string that holds the interstitial XML document.
func (a *Ad) UnmarshalJSON(data []byte) error {
	raw, err := common.UnwrapJSONString(data)
	if err != nil {
		return err
	}
	ad, err := Parse(string(bytes.TrimSpace(raw)))
	if err != nil {
		return err
	}
	*a = ad
	return nil
}

// MarshalJSON writes the original adm text as a JSON string.
func (a Ad) MarshalJSON() ([]byte, error) {
	return common.MarshalString(a.Raw)
}

var _ json.Unmarshaler = (*Ad)(nil)
