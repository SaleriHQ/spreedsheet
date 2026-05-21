package tests

import (
	"bytes"
	"mime/multipart"
	"testing"

	"spreadsheet/api/internal/handler"
)

type testMultipartFile struct {
	*bytes.Reader
}

func (f *testMultipartFile) Close() error { return nil }

func TestGetContentType_DetectsPNG(t *testing.T) {
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
	file := &testMultipartFile{Reader: bytes.NewReader(pngBytes)}

	got := handler.GetContentType(file)
	if got != "image/png" {
		t.Fatalf("GetContentType() = %q, want %q", got, "image/png")
	}
}

func TestDetectTypeAndExt_UsesExtensionFallback(t *testing.T) {
	plainText := []byte("not really a csv payload")
	file := &testMultipartFile{Reader: bytes.NewReader(plainText)}
	header := &multipart.FileHeader{
		Filename: "test.csv",
		Header:   map[string][]string{},
	}

	contentType, ext, ok := handler.DetectTypeAndExt(file, header, handler.AllowedDocTypes)
	if !ok {
		t.Fatal("DetectTypeAndExt() ok = false, want true")
	}
	if ext != ".csv" {
		t.Fatalf("DetectTypeAndExt() ext = %q, want %q", ext, ".csv")
	}
	if contentType != "text/csv" {
		t.Fatalf("DetectTypeAndExt() contentType = %q, want %q", contentType, "text/csv")
	}
}
