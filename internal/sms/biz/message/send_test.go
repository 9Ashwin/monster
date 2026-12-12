package message

import (
	"reflect"
	"testing"
)

func TestMaskPhone(t *testing.T) {
	tests := []struct {
		phone string
		want  string
	}{
		{phone: "", want: ""},
		{phone: "1234567", want: "1234567"},
		{phone: "13800138000", want: "138****8000"},
	}

	for _, tt := range tests {
		if got := maskPhone(tt.phone); got != tt.want {
			t.Errorf("maskPhone(%q) = %q, want %q", tt.phone, got, tt.want)
		}
	}
}

func TestSplitList(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{in: "", want: nil},
		{in: "dummy", want: []string{"dummy"}},
		{in: "aliyun, dummy", want: []string{"aliyun", "dummy"}},
		{in: " aliyun ,dummy ", want: []string{"aliyun", "dummy"}},
	}

	for _, tt := range tests {
		if got := splitList(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("splitList(%q) = %#v, want %#v", tt.in, got, tt.want)
		}
	}
}
