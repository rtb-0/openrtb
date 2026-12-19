// Package vast reads a VAST document stored in adm: the fields an ad server
// needs to show a linear video ad and count its events. The original XML is
// kept in Raw. Unknown elements stay there and are not rewritten.
package vast

import (
	"bytes"
	"encoding/xml"
	"io"
	"strconv"
	"strings"

	"github.com/rtb-0/openrtb/common"
)

// Document is a VAST payload carried in an OpenRTB adm string.
type Document struct {
	Raw     string
	Version string
	Ads     []Ad
}

// Ad is one VAST Ad element, either an InLine or a Wrapper.
type Ad struct {
	ID          string
	Inline      bool
	Wrapper     bool
	Conditional bool
	AdTagURI    string
	Title       string
	Description string
	Impressions []string
	// Viewable holds the ViewableImpression/Viewable URLs (VAST 4).
	Viewable []string
	// MediaFiles are the media URLs of all linear creatives, as in Media.
	MediaFiles []string
	Creatives  []Creative
}

// Creative is one Creative element. Linear is false for companion and
// non-linear creatives, which carry no fields here.
type Creative struct {
	ID     string
	Linear bool
	// Duration of the linear creative in seconds, 0 when absent or invalid.
	Duration     float64
	ClickThrough string
	// ClickTrackers holds ClickTracking and CustomClick URLs.
	ClickTrackers []string
	Media         []MediaFile
	Icons         []Icon
}

// MediaFile is one Linear/MediaFiles/MediaFile.
type MediaFile struct {
	URL      string
	Type     string
	Delivery string
	Width    int64
	Height   int64
	Bitrate  int64
}

// Icon is one Linear/Icons/Icon with a static resource.
type Icon struct {
	URL          string
	CreativeType string
	Width        int64
	Height       int64
}

type xmlDoc struct {
	XMLName xml.Name `xml:"VAST"`
	Version string   `xml:"version,attr"`
	Ads     []xmlAd  `xml:"Ad"`
}

type xmlAd struct {
	ID          string   `xml:"id,attr"`
	Conditional bool     `xml:"conditionalAd,attr"`
	InLine      *xmlBody `xml:"InLine"`
	Wrapper     *xmlBody `xml:"Wrapper"`
}

type xmlBody struct {
	AdTagURI    string   `xml:"VASTAdTagURI"`
	AdTitle     string   `xml:"AdTitle"`
	Description string   `xml:"Description"`
	Impressions []string `xml:"Impression"`
	Viewable    []string `xml:"ViewableImpression>Viewable"`
	Creatives   struct {
		Creative []xmlCreative `xml:"Creative"`
	} `xml:"Creatives"`
}

type xmlCreative struct {
	ID     string `xml:"id,attr"`
	Linear *struct {
		Duration   string `xml:"Duration"`
		MediaFiles struct {
			MediaFile []struct {
				URL      string `xml:",chardata"`
				Type     string `xml:"type,attr"`
				Delivery string `xml:"delivery,attr"`
				Width    int64  `xml:"width,attr"`
				Height   int64  `xml:"height,attr"`
				Bitrate  int64  `xml:"bitrate,attr"`
			} `xml:"MediaFile"`
		} `xml:"MediaFiles"`
		VideoClicks struct {
			ClickThrough  []string `xml:"ClickThrough"`
			ClickTracking []string `xml:"ClickTracking"`
			CustomClick   []string `xml:"CustomClick"`
		} `xml:"VideoClicks"`
		Icons struct {
			Icon []struct {
				Width          int64 `xml:"width,attr"`
				Height         int64 `xml:"height,attr"`
				StaticResource struct {
					URL          string `xml:",chardata"`
					CreativeType string `xml:"creativeType,attr"`
				} `xml:"StaticResource"`
			} `xml:"Icon"`
		} `xml:"Icons"`
	} `xml:"Linear"`
}

// Parse reads VAST XML text.
func Parse(text string) (Document, error) {
	text = strings.TrimSpace(text)
	d := Document{Raw: text}
	dec := xml.NewDecoder(strings.NewReader(text))
	// adm comes from a JSON string and is already UTF-8: a declared charset
	// must not be decoded a second time.
	dec.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) {
		return input, nil
	}
	var doc xmlDoc
	if err := dec.Decode(&doc); err != nil {
		return d, err
	}
	d.Version = doc.Version
	for _, src := range doc.Ads {
		ad := Ad{ID: src.ID, Conditional: src.Conditional}
		body := src.InLine
		if src.InLine != nil {
			ad.Inline = true
		}
		if src.Wrapper != nil {
			ad.Wrapper = true
			body = src.Wrapper
		}
		if body != nil {
			ad.AdTagURI = strings.TrimSpace(body.AdTagURI)
			ad.Title = strings.TrimSpace(body.AdTitle)
			ad.Description = strings.TrimSpace(body.Description)
			ad.Impressions = trimAll(body.Impressions)
			ad.Viewable = trimAll(body.Viewable)
			for _, src := range body.Creatives.Creative {
				c := creative(src)
				for _, m := range c.Media {
					ad.MediaFiles = append(ad.MediaFiles, m.URL)
				}
				ad.Creatives = append(ad.Creatives, c)
			}
		}
		d.Ads = append(d.Ads, ad)
	}
	return d, nil
}

func creative(src xmlCreative) Creative {
	c := Creative{ID: src.ID}
	l := src.Linear
	if l == nil {
		return c
	}
	c.Linear = true
	c.Duration = ParseDuration(l.Duration)
	if links := trimAll(l.VideoClicks.ClickThrough); len(links) > 0 {
		c.ClickThrough = links[0]
	}
	c.ClickTrackers = append(trimAll(l.VideoClicks.ClickTracking), trimAll(l.VideoClicks.CustomClick)...)
	for _, m := range l.MediaFiles.MediaFile {
		if u := strings.TrimSpace(m.URL); u != "" {
			c.Media = append(c.Media, MediaFile{
				URL: u, Type: strings.TrimSpace(m.Type), Delivery: strings.TrimSpace(m.Delivery),
				Width: m.Width, Height: m.Height, Bitrate: m.Bitrate,
			})
		}
	}
	for _, i := range l.Icons.Icon {
		if u := strings.TrimSpace(i.StaticResource.URL); u != "" {
			c.Icons = append(c.Icons, Icon{
				URL: u, CreativeType: strings.TrimSpace(i.StaticResource.CreativeType),
				Width: i.Width, Height: i.Height,
			})
		}
	}
	return c
}

// ParseDuration reads a VAST time "HH:MM:SS" or "HH:MM:SS.mmm" in seconds.
// It returns 0 for an empty or malformed value.
func ParseDuration(s string) float64 {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 3 {
		return 0
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	sec, err3 := strconv.ParseFloat(parts[2], 64)
	if err1 != nil || err2 != nil || err3 != nil || h < 0 || m < 0 || m > 59 || sec < 0 || sec >= 60 {
		return 0
	}
	return float64(h*3600+m*60) + sec
}

// UnmarshalJSON reads a JSON string that holds a VAST XML document.
func (d *Document) UnmarshalJSON(data []byte) error {
	raw, err := common.UnwrapJSONString(data)
	if err != nil {
		return err
	}
	doc, err := Parse(string(bytes.TrimSpace(raw)))
	*d = doc
	return err
}

// MarshalJSON writes the original VAST text as a JSON string.
func (d Document) MarshalJSON() ([]byte, error) {
	return common.MarshalString(d.Raw)
}

func trimAll(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
