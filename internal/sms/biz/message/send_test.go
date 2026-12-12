package message

import (
	"reflect"
	"testing"
)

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
