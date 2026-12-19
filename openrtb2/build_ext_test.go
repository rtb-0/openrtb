package openrtb2_test

import (
	"encoding/json"
	"testing"

	"github.com/rtb-0/openrtb/common"
	"github.com/rtb-0/openrtb/openrtb2"
)

func TestImpSetInterstitialAndMergeExt(t *testing.T) {
	imp := openrtb2.BannerImp("1", 300, 250).SetInterstitial(true)
	imp.Ext = common.Ext(`{"keep":true}`)
	if err := imp.MergeExt(map[string]any{"type": "pop"}); err != nil {
		t.Fatal(err)
	}
	if imp.Instl != 1 || string(imp.Ext) != `{"keep":true,"type":"pop"}` {
		t.Fatalf("imp %+v ext %s", imp, imp.Ext)
	}
	imp.SetInterstitial(false)
	if imp.Instl != 0 {
		t.Fatal("instl not reset")
	}
}

func TestDowngrade25(t *testing.T) {
	gdpr := int8(1)
	req := openrtb2.NewBidRequest("r1").AddImp(openrtb2.BannerImp("1", 300, 250))
	req.Regs = &openrtb2.Regs{GDPR: &gdpr, USPrivacy: "1YNN", Ext: common.Ext(`{"other":1}`)}
	req.User = &openrtb2.User{ID: "u", Consent: "CO-consent", EIDs: []openrtb2.EID{{Source: "id5-sync.com"}}}
	req.Source = &openrtb2.Source{SChain: &openrtb2.SupplyChain{Complete: 1, Ver: "1.0"}}

	if err := req.Downgrade25(); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Regs struct {
			GDPR *int8          `json:"gdpr"`
			Ext  map[string]any `json:"ext"`
		} `json:"regs"`
		User struct {
			Consent string         `json:"consent"`
			EIDs    []any          `json:"eids"`
			Ext     map[string]any `json:"ext"`
		} `json:"user"`
		Source struct {
			SChain any            `json:"schain"`
			Ext    map[string]any `json:"ext"`
		} `json:"source"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Regs.GDPR != nil || got.Regs.Ext["gdpr"] != float64(1) || got.Regs.Ext["us_privacy"] != "1YNN" || got.Regs.Ext["other"] != float64(1) {
		t.Fatalf("regs %s", out)
	}
	if got.User.Consent != "" || got.User.EIDs != nil || got.User.Ext["consent"] != "CO-consent" || got.User.Ext["eids"] == nil {
		t.Fatalf("user %s", out)
	}
	if got.Source.SChain != nil || got.Source.Ext["schain"] == nil {
		t.Fatalf("source %s", out)
	}
}

func TestDowngrade25NothingToMove(t *testing.T) {
	req := openrtb2.NewBidRequest("r1")
	req.User = &openrtb2.User{ID: "u"}
	if err := req.Downgrade25(); err != nil {
		t.Fatal(err)
	}
	if req.User.Ext != nil {
		t.Fatalf("ext created: %s", req.User.Ext)
	}
}
