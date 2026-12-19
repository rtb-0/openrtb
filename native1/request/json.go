package request

import (
	"bytes"
	"encoding/json"

	"github.com/rtb-0/openrtb/common"
)

// UnmarshalJSON accepts a native request object, a JSON string containing that object,
// or a Native 1.0 document wrapped in {"native": ...}; the last sets Wrapped.
// https://github.com/InteractiveAdvertisingBureau/Native-Ads/blob/main/OpenRTB-Native-Ads-Specification-Final-1.2.md
func (r *Request) UnmarshalJSON(data []byte) error {
	text, err := common.UnwrapJSONString(data)
	if err != nil {
		return err
	}
	raw, err := common.UnwrapNativeRoot(text)
	if err != nil {
		return err
	}
	type alias Request
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = Request(v)
	r.Wrapped = !bytes.Equal(bytes.TrimSpace(raw), bytes.TrimSpace(text))
	return nil
}

// MarshalJSON writes the request object, inside {"native": ...} when Wrapped is set.
func (r Request) MarshalJSON() ([]byte, error) {
	type alias Request
	if r.Wrapped {
		return json.Marshal(struct {
			Native alias `json:"native"`
		}{alias(r)})
	}
	return json.Marshal(alias(r))
}
