package types

import "testing"

func TestWrapperKeysAreDistinctAndPrefixed(t *testing.T) {
	const (
		template = "tpl-1"
		mobile   = "13800000000"
	)

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "template", got: WrapperTemplate(template), want: TemplateM + ":" + template},
		{name: "template config", got: WrapperTemplateCfg(template), want: TemplateCfg + ":" + template},
		{name: "template count", got: WrapperTemplateCount(template), want: TemplateCount + ":" + template},
		{name: "mobile count", got: WrapperMobileCount(template, mobile), want: MobileCount + ":" + template + ":" + mobile},
		{name: "time interval", got: WrapperTimeInterval(template, mobile), want: TimeInterval + ":" + template + ":" + mobile},
		{name: "verification code", got: WrapperCode(template, mobile), want: TemplateTypeVerificationCode + ":" + template + ":" + mobile},
	}

	seen := make(map[string]string, len(tests))
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
		if other, dup := seen[tt.got]; dup {
			t.Errorf("%s collides with %s: %q", tt.name, other, tt.got)
		}
		seen[tt.got] = tt.name
	}
}
