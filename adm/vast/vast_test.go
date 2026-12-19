package vast

import (
	"encoding/json"
	"testing"
)

const inline = `<?xml version="1.0" encoding="UTF-8"?>
<VAST version="4.0"><Ad id="a1"><InLine>
 <AdTitle><![CDATA[Title]]></AdTitle><Description>Desc</Description>
 <Impression><![CDATA[https://imp.example/1]]></Impression>
 <ViewableImpression><Viewable><![CDATA[https://view.example]]></Viewable></ViewableImpression>
 <Creatives><Creative id="c1"><Linear>
  <Duration>00:00:15.500</Duration>
  <MediaFiles>
   <MediaFile delivery="progressive" type="video/mp4" width="640" height="360" bitrate="800"><![CDATA[ https://cdn.example/v.mp4 ]]></MediaFile>
  </MediaFiles>
  <VideoClicks>
   <ClickThrough><![CDATA[https://land.example]]></ClickThrough>
   <ClickTracking><![CDATA[https://ct.example]]></ClickTracking>
   <CustomClick><![CDATA[https://cc.example]]></CustomClick>
  </VideoClicks>
  <Icons><Icon width="20" height="20"><StaticResource creativeType="image/png"><![CDATA[https://icon.example/i.png]]></StaticResource></Icon></Icons>
 </Linear></Creative></Creatives>
</InLine></Ad></VAST>`

func TestParseInline(t *testing.T) {
	d, err := Parse(inline)
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != "4.0" || len(d.Ads) != 1 {
		t.Fatalf("doc = %+v", d)
	}
	ad := d.Ads[0]
	if !ad.Inline || ad.Title != "Title" || ad.Description != "Desc" || ad.Impressions[0] != "https://imp.example/1" || ad.Viewable[0] != "https://view.example" {
		t.Fatalf("ad = %+v", ad)
	}
	c := ad.Creatives[0]
	if !c.Linear || c.Duration != 15.5 || c.ClickThrough != "https://land.example" || len(c.ClickTrackers) != 2 {
		t.Fatalf("creative = %+v", c)
	}
	m := c.Media[0]
	if m.URL != "https://cdn.example/v.mp4" || m.Type != "video/mp4" || m.Width != 640 || m.Bitrate != 800 || m.Delivery != "progressive" {
		t.Fatalf("media = %+v", m)
	}
	if c.Icons[0].URL != "https://icon.example/i.png" || c.Icons[0].CreativeType != "image/png" || c.Icons[0].Width != 20 {
		t.Fatalf("icons = %+v", c.Icons)
	}
	if ad.MediaFiles[0] != m.URL {
		t.Fatalf("media files = %v", ad.MediaFiles)
	}
}

func TestParseWrapperAndJSON(t *testing.T) {
	text := `<VAST version="3.0"><Ad conditionalAd="true"><Wrapper><VASTAdTagURI><![CDATA[https://tag.example]]></VASTAdTagURI><Creatives><Creative><Linear><VideoClicks><ClickThrough>https://l</ClickThrough></VideoClicks></Linear></Creative></Creatives></Wrapper></Ad></VAST>`
	raw, _ := json.Marshal(text)
	var d Document
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	ad := d.Ads[0]
	if !ad.Wrapper || !ad.Conditional || ad.AdTagURI != "https://tag.example" || ad.Creatives[0].ClickThrough != "https://l" {
		t.Fatalf("ad = %+v", ad)
	}
	out, _ := json.Marshal(d)
	if string(out) != string(raw) {
		t.Fatalf("round trip %s", out)
	}
	if _, err := Parse("<VAST"); err == nil {
		t.Fatal("broken XML must fail")
	}
}

func TestParseDuration(t *testing.T) {
	for in, want := range map[string]float64{"00:00:30": 30, "01:02:03.250": 3723.25, "": 0, "1:2": 0, "00:61:00": 0, "x:00:00": 0} {
		if got := ParseDuration(in); got != want {
			t.Errorf("ParseDuration(%q) = %v, want %v", in, got, want)
		}
	}
}
