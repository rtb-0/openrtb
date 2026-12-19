package openrtb2

import "github.com/rtb-0/openrtb/common"

// Protocol versions a request can be written for.
const (
	Version25 = "2.5"
	Version26 = "2.6"
)

// Downgrade25 rewrites a request for an OpenRTB 2.5 bidder.
// OpenRTB 2.6 promoted several extensions to regular fields; 2.5 bidders read
// them from ext under the same names. Downgrade25 moves them back:
//
//   - regs.gdpr, regs.us_privacy → regs.ext
//   - user.consent, user.eids → user.ext
//   - source.schain → source.ext
//
// An existing key in ext is replaced. Other 2.6-only fields are left as they
// are: a 2.5 bidder ignores fields it does not know.
func (r *BidRequest) Downgrade25() error {
	if r.Regs != nil {
		fields := map[string]any{}
		if r.Regs.GDPR != nil {
			fields["gdpr"] = *r.Regs.GDPR
		}
		if r.Regs.USPrivacy != "" {
			fields["us_privacy"] = r.Regs.USPrivacy
		}
		if err := moveToExt(&r.Regs.Ext, fields); err != nil {
			return err
		}
		r.Regs.GDPR = nil
		r.Regs.USPrivacy = ""
	}
	if r.User != nil {
		fields := map[string]any{}
		if r.User.Consent != "" {
			fields["consent"] = r.User.Consent
		}
		if len(r.User.EIDs) > 0 {
			fields["eids"] = r.User.EIDs
		}
		if err := moveToExt(&r.User.Ext, fields); err != nil {
			return err
		}
		r.User.Consent = ""
		r.User.EIDs = nil
	}
	if r.Source != nil && r.Source.SChain != nil {
		if err := moveToExt(&r.Source.Ext, map[string]any{"schain": r.Source.SChain}); err != nil {
			return err
		}
		r.Source.SChain = nil
	}
	return nil
}

func moveToExt(ext *common.Ext, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	v, err := ext.With(fields)
	if err != nil {
		return err
	}
	*ext = v
	return nil
}
