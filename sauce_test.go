// Package sauce to handle the reading and parsing of embedded SAUCE metadata.
package sauce_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/bengarrett/sauce"
	"github.com/bengarrett/sauce/internal/layout"
)

const example = "static/sauce.txt"

func TestTrim(t *testing.T) {
	t.Parallel()

	none := []byte("This is a string without any SAUCE.")
	if got := sauce.Trim(none); !reflect.DeepEqual(got, none) {
		t.Errorf("Trim() = %q, want %q", got, none)
	}

	fake := bytes.Clone(none)
	fake = append(fake, layout.SauceSeek...)
	fake = append(fake, []byte(strings.Repeat("?", 128))...)
	if got := sauce.Trim(fake); !reflect.DeepEqual(got, none) {
		t.Errorf("Trim() = %q, want %q", got, none)
	}

	raw, err := static.ReadFile(example)
	if err != nil {
		t.Fatalf("Trim() %v error: %v", example, err)
	}
	const wantL = 1120
	if got := sauce.Trim(raw); len(got) != wantL {
		t.Errorf("Trim() length = %d, want %d", len(got), wantL)
		t.Errorf("Trim() = %q", got)
	}

	onlySauce := raw[sauce.Index(raw):]
	if got := sauce.Trim(onlySauce); len(got) != 0 {
		t.Errorf("Trim(onlySauce) length = %d, want 0", len(got))
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	raw, err := static.ReadFile(example)
	if err != nil {
		t.Fatalf("Decode() %v error: %v", example, err)
	}
	got := sauce.Decode(raw)
	const wantT = "Sauce title"
	if got.Title != wantT {
		t.Errorf("Decode().Title = %q, want %q", got.Title, wantT)
	}
	const wantA = "Sauce author"
	if got.Author != wantA {
		t.Errorf("Decode().Author = %q, want %q", got.Author, wantA)
	}
}

func TestJSON(t *testing.T) {
	t.Parallel()

	const id, ver = "SAUCE", "00"
	raw, err := static.ReadFile(example)
	if err != nil {
		t.Fatalf("JSON() %v error: %v", example, err)
	}
	rec := sauce.Decode(raw)
	// test json
	gotData, err := rec.JSON()
	if err != nil {
		t.Errorf("JSON() %v error: %v", example, err)
		return
	}
	var res sauce.Record
	if err := json.Unmarshal(gotData, &res); err != nil {
		t.Errorf("Unmarshal error: %v", err)
	}
	if res.ID != id {
		t.Errorf("Unmarshal ID got: %v, want %v", res.ID, id)
	}
	if res.Version != ver {
		t.Errorf("Unmarshal Version got: %v, want %v", res.Version, ver)
	}
	const want = "character width"
	if s := res.Info.Info1.Info; s != want {
		t.Errorf("Unmarshal Info Info1 got: %v, want %v", s, want)
	}
	const value = 977
	if v := res.Info.Info1.Value; v != value {
		t.Errorf("Unmarshal Value Info1 got: %v, want %v", v, value)
	}
	// test json tab indent
	gotData, err = rec.JSONIndent("\t")
	if err != nil {
		t.Errorf("JSONIndent() %v error: %v", example, err)
		return
	}
	res = sauce.Record{}
	if err := json.Unmarshal(gotData, &res); err != nil {
		t.Errorf("Unmarshal error: %v", err)
	}
	if res.ID != id {
		t.Errorf("Unmarshal ID got: %v, want %v", res.ID, id)
	}
	if res.Version != ver {
		t.Errorf("Unmarshal Version got: %v, want %v", res.Version, ver)
	}
}

func TestXML(t *testing.T) {
	t.Parallel()

	const id, ver = "SAUCE", "00"
	raw, err := static.ReadFile(example)
	if err != nil {
		t.Fatalf("XML() %v error: %v", example, err)
	}
	rec := sauce.Decode(raw)
	gotData, err := rec.XMLIndent("  ")
	if err != nil {
		t.Fatalf("XML() %v error: %v", example, err)
	}
	var res sauce.Record
	if err := xml.Unmarshal(gotData, &res); err != nil {
		t.Errorf("Unmarshal error: %v", err)
		s := strings.Split(string(gotData), "\n")
		for i, row := range s {
			t.Logf("%d. %s", i+1, row)
		}
		return
	}
	if res.ID != id {
		t.Errorf("Unmarshal ID got: %v, want %v", res.ID, id)
	}
	if res.Version != ver {
		t.Errorf("Unmarshal Version got: %v, want %v", res.Version, ver)
	}
}

func TestRead(t *testing.T) {
	t.Parallel()

	raw, err := static.ReadFile(example)
	if err != nil {
		t.Fatalf("Read() %v error: %v", example, err)
	}

	t.Run("large ReadSeeker", func(t *testing.T) {
		t.Parallel()
		const payloadSize = 100 * 1024
		large := append(bytes.Repeat([]byte("A"), payloadSize), raw[sauce.Index(raw):]...)
		got, err := sauce.Read(bytes.NewReader(large))
		if err != nil {
			t.Fatalf("Read(large) error: %v", err)
		}
		if !got.Valid() || got.Title != "Sauce title" {
			t.Errorf("Read(large) = %+v, want valid record with title %q", got, "Sauce title")
		}
	})

	t.Run("plain io.Reader", func(t *testing.T) {
		t.Parallel()
		r := struct{ io.Reader }{bytes.NewReader(raw)}
		got, err := sauce.Read(r)
		if err != nil {
			t.Fatalf("Read(plain) error: %v", err)
		}
		if !got.Valid() || got.Title != "Sauce title" {
			t.Errorf("Read(plain) = %+v, want valid record with title %q", got, "Sauce title")
		}
	})

	t.Run("reader error", func(t *testing.T) {
		t.Parallel()
		_, err := sauce.Read(iotest.ErrReader(io.ErrUnexpectedEOF))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("Read(ErrReader) error = %v, want %v", err, io.ErrUnexpectedEOF)
		}
	})
}
