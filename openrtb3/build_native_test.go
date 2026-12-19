package openrtb3_test

import (
	"testing"

	"github.com/rtb-0/openrtb/adcom1"
	"github.com/rtb-0/openrtb/openrtb3"
)

func TestNativeItem(t *testing.T) {
	item := openrtb3.NativeItem("1", adcom1.NativeFormat{}).SetInterstitial(true)
	if err := item.MergeExt(map[string]any{"type": "push"}); err != nil {
		t.Fatal(err)
	}
	req := openrtb3.NewRequest("r1").AddItem(item)
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	d := req.Item[0].Spec.Placement.Display
	if d.NativeFmt == nil || d.Instl != 1 || string(req.Item[0].Ext) != `{"type":"push"}` {
		t.Fatalf("item %+v", req.Item[0])
	}
}

func TestPopunderItemInterstitial(t *testing.T) {
	item := openrtb3.PopunderItem("1").SetInterstitial(true)
	if item.Spec.Placement.Display.Instl != 1 {
		t.Fatal("instl not set")
	}
	off := openrtb3.PopunderItem("2").SetInterstitial(false)
	if off.Spec.Placement != nil {
		t.Fatal("placement created for instl=0")
	}
}
