package layout_test

import (
	"reflect"
	"testing"

	"github.com/bengarrett/sauce/internal/layout"
)

func Test_Data_Sizes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		filesize layout.FileSize
		want     layout.Sizes
	}{
		{"none", layout.FileSize([4]byte{}), layout.Sizes{0, "0", "0"}},
		{"1 byte", layout.FileSize([4]byte{1}), layout.Sizes{1, "1B", "1B"}},
		{"100 kB", layout.FileSize([4]byte{0xa0, 0x86, 0x01, 0x00}), layout.Sizes{100000, "100.0 kB", "97.7 KiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := &layout.Layout{
				Filesize: tt.filesize,
			}
			if got := d.Sizes(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Layout.Sizes() = %v, want %v", got, tt.want)
			}
		})
	}
}
