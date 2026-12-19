package secure_test

import (
	"testing"

	"github.com/rtb-0/openrtb/adm/secure"
)

func TestHasInsecureResource(t *testing.T) {
	tests := []struct {
		markup string
		want   bool
	}{
		{`<img src="https://cdn.example.com/a.png">`, false},
		{`<img src="http://cdn.example.com/a.png">`, true},
		{`<IMG SRC="HTTP://cdn.example.com/a.png">`, true},
		{`<VAST xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" version="4.0"></VAST>`, false},
		{`<svg xmlns="http://www.w3.org/2000/svg"><image href="http://x.example/a.png"/></svg>`, true},
		{``, false},
	}
	for _, tt := range tests {
		if got := secure.HasInsecureResource(tt.markup); got != tt.want {
			t.Errorf("HasInsecureResource(%q) = %v, want %v", tt.markup, got, tt.want)
		}
	}
}
