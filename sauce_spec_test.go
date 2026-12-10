package sauce_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/bengarrett/sauce"
	"github.com/bengarrett/sauce/internal/layout"
)

// specRecord describes a synthetic SAUCE v00 record for end-to-end spec tests.
type specRecord struct {
	body     []byte
	title    string
	author   string
	group    string
	date     string // CCYYMMDD
	fileSize uint32
	dataType uint8
	fileType uint8
	tinfo1   uint16
	tinfo2   uint16
	tinfo3   uint16
	tinfo4   uint16
	tflags   uint8
	font     string
	comments []string
}

// buildSpecBytes encodes r into a valid SAUCE v00 byte stream:
// [body] + [EOF 0x1A] + [optional COMNT + N*64-byte lines] + [128-byte SAUCE record].
func buildSpecBytes(r specRecord) []byte {
	var buf bytes.Buffer
	buf.Write(r.body)
	buf.WriteByte(sauce.EOF)

	if len(r.comments) > 0 {
		buf.WriteString("COMNT")
		for _, line := range r.comments {
			var fixed [64]byte
			for i := range fixed {
				fixed[i] = ' '
			}
			copy(fixed[:], line)
			buf.Write(fixed[:])
		}
	}

	var rec [128]byte
	copy(rec[0:5], sauce.ID)
	copy(rec[5:7], sauce.Version)
	copyPadded(rec[7:42], r.title)
	copyPadded(rec[42:62], r.author)
	copyPadded(rec[62:82], r.group)
	if r.date == "" {
		r.date = "20260101"
	}
	copy(rec[82:90], r.date)
	binary.LittleEndian.PutUint32(rec[90:94], r.fileSize)
	rec[94] = r.dataType
	rec[95] = r.fileType
	binary.LittleEndian.PutUint16(rec[96:98], r.tinfo1)
	binary.LittleEndian.PutUint16(rec[98:100], r.tinfo2)
	binary.LittleEndian.PutUint16(rec[100:102], r.tinfo3)
	binary.LittleEndian.PutUint16(rec[102:104], r.tinfo4)
	rec[104] = uint8(len(r.comments)) //nolint:gosec // test helper uses small comment counts
	rec[105] = r.tflags
	copy(rec[106:128], r.font) // null-padded per SAUCE spec

	buf.Write(rec[:])
	return buf.Bytes()
}

func copyPadded(dst []byte, s string) {
	for i := range dst {
		dst[i] = ' '
	}
	copy(dst, s)
}

type specDataTypeCase struct {
	name      string
	rec       specRecord
	wantData  layout.TypeOfData
	wantInfo1 string
	wantInfo2 string
	wantInfo3 string
	wantFont  string
}

func specDataTypeCases(body []byte) []specDataTypeCase {
	return []specDataTypeCase{
		{name: "None", rec: specRecord{body: body, title: "None", dataType: 0}, wantData: layout.Nones},
		{
			name:      "Character/ANSi",
			rec:       specRecord{body: body, title: "ANSi Art", author: "Artist", group: "ACiD", dataType: 1, fileType: 1, tinfo1: 80, tinfo2: 25, font: "IBM VGA"},
			wantData:  layout.Characters,
			wantInfo1: "character width", wantInfo2: "number of lines", wantFont: "IBM VGA",
		},
		{
			name:      "Character/RIPScript",
			rec:       specRecord{body: body, title: "RIP", dataType: 1, fileType: 3, tinfo1: 640, tinfo2: 350, tinfo3: 16},
			wantData:  layout.Characters,
			wantInfo1: "pixel width", wantInfo2: "character screen height", wantInfo3: "number of colors",
		},
		{name: "Character/HTML", rec: specRecord{body: body, title: "Page", dataType: 1, fileType: 6}, wantData: layout.Characters},
		{
			name:      "Bitmap/PNG",
			rec:       specRecord{body: body, title: "Image", dataType: 2, fileType: 10, tinfo1: 320, tinfo2: 200, tinfo3: 8},
			wantData:  layout.Bitmaps,
			wantInfo1: "pixel width", wantInfo2: "pixel height", wantInfo3: "pixel depth",
		},
		{name: "Vector/DXF", rec: specRecord{body: body, title: "CAD", dataType: 3}, wantData: layout.Vectors},
		{
			name:      "Audio/SMP8",
			rec:       specRecord{body: body, title: "Sample", dataType: 4, fileType: 16, tinfo1: 44100},
			wantData:  layout.Audios,
			wantInfo1: "sample rate",
		},
		{name: "BinaryText", rec: specRecord{body: body, title: "BIN", dataType: 5, fileType: 80, font: "IBM VGA"}, wantData: layout.BinaryTexts, wantFont: "IBM VGA"},
		{
			name:      "XBin",
			rec:       specRecord{body: body, title: "XBIN", dataType: 6, tinfo1: 80, tinfo2: 50},
			wantData:  layout.XBins,
			wantInfo1: "character width", wantInfo2: "number of lines",
		},
		{name: "Archive/ZIP", rec: specRecord{body: body, title: "Pack", dataType: 7}, wantData: layout.Archives},
		{name: "Executable", rec: specRecord{body: body, title: "Tool", dataType: 8}, wantData: layout.Executables},
	}
}

// TestSpecDataTypes verifies end-to-end decoding across all 9 SAUCE DataTypes.
func TestSpecDataTypes(t *testing.T) {
	t.Parallel()

	body := []byte("payload")
	for _, tc := range specDataTypeCases(body) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := buildSpecBytes(tc.rec)

			got, err := sauce.Read(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("Read() error: %v", err)
			}
			if !got.Valid() {
				t.Fatalf("expected valid SAUCE record, got %+v", got)
			}
			if got.Data.Type != tc.wantData {
				t.Errorf("Data.Type = %v, want %v", got.Data.Type, tc.wantData)
			}
			if got.Info.Info1.Info != tc.wantInfo1 {
				t.Errorf("Info1.Info = %q, want %q", got.Info.Info1.Info, tc.wantInfo1)
			}
			if got.Info.Info2.Info != tc.wantInfo2 {
				t.Errorf("Info2.Info = %q, want %q", got.Info.Info2.Info, tc.wantInfo2)
			}
			if got.Info.Info3.Info != tc.wantInfo3 {
				t.Errorf("Info3.Info = %q, want %q", got.Info.Info3.Info, tc.wantInfo3)
			}
			if got.Info.Font != tc.wantFont {
				t.Errorf("Font = %q, want %q", got.Info.Font, tc.wantFont)
			}
			if trimmed := sauce.Trim(raw); !bytes.Equal(trimmed, body) {
				t.Errorf("Trim() = %q, want %q", trimmed, body)
			}
		})
	}
}

// TestSpecANSIFlags verifies decoding of valid TFlags bit combinations
// (bit 0: non-blink, bits 1-2: letter spacing, bits 3-4: aspect ratio).
func TestSpecANSIFlags(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		flags uint8
		wantB string
		wantL string
		wantA string
	}{
		{
			name:  "all zero (defaults)",
			flags: 0b00000,
			wantB: "blink mode",
			wantL: "no preference",
			wantA: "no preference",
		},
		{
			name:  "iCE color + 8px + stretch pixels",
			flags: 0b01011,
			wantB: "non-blink mode",
			wantL: "select 8 pixel font",
			wantA: "stretch pixels",
		},
		{
			name:  "blink + 9px + square pixels",
			flags: 0b10100,
			wantB: "blink mode",
			wantL: "select 9 pixel font",
			wantA: "square pixels",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := buildSpecBytes(specRecord{
				body: []byte("ansi"), dataType: 1, fileType: 1, tflags: tc.flags,
			})
			got := sauce.Decode(raw)
			if got.Info.Flags.B.Info != tc.wantB {
				t.Errorf("Flags.B = %q, want %q", got.Info.Flags.B.Info, tc.wantB)
			}
			if got.Info.Flags.LS.Info != tc.wantL {
				t.Errorf("Flags.LS = %q, want %q", got.Info.Flags.LS.Info, tc.wantL)
			}
			if got.Info.Flags.AR.Info != tc.wantA {
				t.Errorf("Flags.AR = %q, want %q", got.Info.Flags.AR.Info, tc.wantA)
			}
		})
	}
}

// TestSpecComments verifies 0, 1, and multi-line COMNT blocks and Trim behavior.
func TestSpecComments(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		body     []byte
		comments []string
	}{
		{name: "no comments", body: bytes.Repeat([]byte("A"), 80), comments: nil},
		{name: "single line", body: bytes.Repeat([]byte("A"), 80), comments: []string{"First comment line."}},
		{name: "multi line", body: bytes.Repeat([]byte("A"), 80), comments: []string{"Line 1", "Line 2", "Line 3"}},
		{name: "small file with comment", body: []byte("tiny"), comments: []string{"Comment on a tiny file."}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := buildSpecBytes(specRecord{
				body: tc.body, dataType: 1, fileType: 1, comments: tc.comments,
			})
			got := sauce.Decode(raw)
			if got.Comnt.Count != len(tc.comments) {
				t.Errorf("Comnt.Count = %d, want %d", got.Comnt.Count, len(tc.comments))
			}
			if len(got.Comnt.Comment) != len(tc.comments) {
				t.Errorf("len(Comnt.Comment) = %d, want %d", len(got.Comnt.Comment), len(tc.comments))
			}
			if trimmed := sauce.Trim(raw); !bytes.Equal(trimmed, tc.body) {
				t.Errorf("Trim() = %q, want %q", trimmed, tc.body)
			}
		})
	}
}
