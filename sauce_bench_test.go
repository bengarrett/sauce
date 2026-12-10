package sauce_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/bengarrett/sauce"
	"github.com/bengarrett/sauce/internal/layout"
)

func loadSample(b *testing.B) []byte {
	b.Helper()
	raw, err := static.ReadFile("static/sauce.txt")
	if err != nil {
		b.Fatalf("failed to load test file: %v", err)
	}
	return raw
}

// Benchmark hot path functions: Index, Decode, Trim

// BenchmarkIndex measures the backwards search for SAUCE record position.
func BenchmarkIndex(b *testing.B) {
	raw := loadSample(b)

	for b.Loop() {
		_ = sauce.Index(raw)
	}
}

// BenchmarkIndexLargeFile tests index search on a larger file to stress backwards search.
func BenchmarkIndexLargeFile(b *testing.B) {
	raw := loadSample(b)

	// Create a larger file by repeating the content
	largeFile := make([]byte, 0, len(raw)*10)
	for range 10 {
		largeFile = append(largeFile, raw...)
	}

	for b.Loop() {
		_ = sauce.Index(largeFile)
	}
}

// BenchmarkDecode measures full SAUCE record parsing (main API).
func BenchmarkDecode(b *testing.B) {
	raw := loadSample(b)

	for b.Loop() {
		_ = sauce.Decode(raw)
	}
}

// BenchmarkTrim measures SAUCE metadata removal.
func BenchmarkTrim(b *testing.B) {
	raw := loadSample(b)

	for b.Loop() {
		_ = sauce.Trim(raw)
	}
}

// BenchmarkRead measures complete file read and parse operation.
func BenchmarkRead(b *testing.B) {
	raw := loadSample(b)

	for b.Loop() {
		reader := bytes.NewReader(raw)
		_, _ = sauce.Read(reader)
	}
}

// BenchmarkReadLargeFile measures Read on a >64KB file to exercise tail-seeking.
func BenchmarkReadLargeFile(b *testing.B) {
	raw := loadSample(b)
	const payloadSize = 100 * 1024
	largeFile := append(bytes.Repeat([]byte("A"), payloadSize), raw[sauce.Index(raw):]...)

	for b.Loop() {
		reader := bytes.NewReader(largeFile)
		_, _ = sauce.Read(reader)
	}
}

// Benchmark component functions

// BenchmarkUnsignedBinary1 measures single-byte binary parsing.
func BenchmarkUnsignedBinary1(b *testing.B) {
	testData := [1]byte{0xFF}

	for b.Loop() {
		_ = layout.UnsignedBinary1(testData)
	}
}

// BenchmarkUnsignedBinary2 measures two-byte binary parsing.
func BenchmarkUnsignedBinary2(b *testing.B) {
	testData := [2]byte{0xFF, 0x00}

	for b.Loop() {
		_ = layout.UnsignedBinary2(testData)
	}
}

// BenchmarkUnsignedBinary4 measures four-byte binary parsing.
func BenchmarkUnsignedBinary4(b *testing.B) {
	testData := [4]byte{0xFF, 0x00, 0x00, 0x00}

	for b.Loop() {
		_ = layout.UnsignedBinary4(testData)
	}
}

// BenchmarkCommentByLine measures comment parsing by fixed 64-byte lines.
func BenchmarkCommentByLine(b *testing.B) {
	// Create test comment data: 3 lines of 64 bytes each
	commentData := []byte(strings.Repeat("A", 64) + strings.Repeat("B", 64) + strings.Repeat("C", 48))

	for b.Loop() {
		_ = layout.CommentByLine(commentData)
	}
}

// BenchmarkCommentByLineLarge measures comment parsing with many lines.
func BenchmarkCommentByLineLarge(b *testing.B) {
	// Create test comment data: 255 lines of 64 bytes each (max SAUCE comments)
	commentData := make([]byte, 255*64)
	for i := range commentData {
		commentData[i] = byte(i % 256)
	}

	for b.Loop() {
		_ = layout.CommentByLine(commentData)
	}
}

// BenchmarkCommentByBreak measures comment parsing by line breaks.
func BenchmarkCommentByBreak(b *testing.B) {
	// Create test comment data with line breaks
	commentData := []byte("Line 1\nLine 2\nLine 3\nLine 4\nLine 5")

	for b.Loop() {
		_ = layout.CommentByBreak(commentData)
	}
}

// Benchmark JSON/XML serialization

// BenchmarkJSON measures JSON serialization.
func BenchmarkJSON(b *testing.B) {
	rec := sauce.Decode(loadSample(b))

	for b.Loop() {
		_, _ = rec.JSON()
	}
}

// BenchmarkJSONIndent measures indented JSON serialization.
func BenchmarkJSONIndent(b *testing.B) {
	rec := sauce.Decode(loadSample(b))

	for b.Loop() {
		_, _ = rec.JSONIndent("    ")
	}
}

// BenchmarkXML measures XML serialization.
func BenchmarkXML(b *testing.B) {
	rec := sauce.Decode(loadSample(b))

	for b.Loop() {
		_, _ = rec.XML()
	}
}

// BenchmarkXMLIndent measures indented XML serialization.
func BenchmarkXMLIndent(b *testing.B) {
	rec := sauce.Decode(loadSample(b))

	for b.Loop() {
		_, _ = rec.XMLIndent("  ")
	}
}

// Benchmark Contains helper function

// BenchmarkContains measures the helper function that checks for SAUCE presence.
func BenchmarkContains(b *testing.B) {
	raw := loadSample(b)

	for b.Loop() {
		_ = sauce.Contains(raw)
	}
}

// BenchmarkFileSizePerformance measures parsing performance with different file sizes.
func BenchmarkFileSizePerformance(b *testing.B) {
	baseFile := loadSample(b)
	sauceTail := baseFile[sauce.Index(baseFile):]

	sizes := []int{1, 10, 100, 1000}
	for _, size := range sizes {
		b.Run(fmt.Sprintf("Size_%dkB", size), func(b *testing.B) {
			largeFile := make([]byte, size*1024, size*1024+len(sauceTail))
			largeFile = append(largeFile, sauceTail...)

			for b.Loop() {
				_ = sauce.Decode(largeFile)
			}
		})
	}
}

// BenchmarkJSONSerializationSize measures JSON serialization with different comment counts.
func BenchmarkJSONSerializationSize(b *testing.B) {
	baseFile := loadSample(b)
	line := strings.Repeat("A", 64)

	commentSizes := []int{0, 1, 10, 100}
	for _, size := range commentSizes {
		b.Run(fmt.Sprintf("Comments_%d", size), func(b *testing.B) {
			rec := sauce.Decode(baseFile)
			lines := make([]string, size)
			for i := range lines {
				lines[i] = line
			}
			rec.Comnt.Count = size
			rec.Comnt.Comment = lines

			for b.Loop() {
				_, _ = rec.JSON()
			}
		})
	}
}

// BenchmarkConcurrentParsing measures performance under concurrent access.
func BenchmarkConcurrentParsing(b *testing.B) {
	raw := loadSample(b)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = sauce.Decode(raw)
		}
	})
}

// BenchmarkInvalidRecords measures performance with invalid/malformed records.
func BenchmarkInvalidRecords(b *testing.B) {
	// Test with empty data
	b.Run("Empty", func(b *testing.B) {
		emptyData := []byte{}
		for b.Loop() {
			_ = sauce.Decode(emptyData)
		}
	})

	// Test with incomplete SAUCE record
	b.Run("Incomplete", func(b *testing.B) {
		incompleteData := []byte("This is some dataSAUCE00")
		for b.Loop() {
			_ = sauce.Decode(incompleteData)
		}
	})

	// Test with corrupted SAUCE record
	b.Run("Corrupted", func(b *testing.B) {
		corruptedData := []byte("This is some dataCORRUPT00")
		for b.Loop() {
			_ = sauce.Decode(corruptedData)
		}
	})
}
