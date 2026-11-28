package services

import (
	"bytes"
	"strings"
	"testing"
)

func TestSaveUploadRejectsDangerousExtension(t *testing.T) {
	svc := &FileService{root: t.TempDir()}
	_, _, _, err := svc.SaveUpload("evil.html", 10, strings.NewReader("<script>alert(1)</script>"))
	if err == nil {
		t.Fatal("expected html upload to be rejected")
	}
}

func TestSaveUploadRejectsOversize(t *testing.T) {
	svc := &FileService{root: t.TempDir()}
	_, _, _, err := svc.SaveUpload("a.png", MaxUploadSize+1, bytes.NewReader([]byte("x")))
	if err == nil {
		t.Fatal("expected oversize upload to be rejected")
	}
}

func TestSaveUploadAcceptsPNG(t *testing.T) {
	svc := &FileService{root: t.TempDir()}
	png := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, bytes.Repeat([]byte{0}, 32)...)
	name, _, _, err := svc.SaveUpload("avatar.png", int64(len(png)), bytes.NewReader(png))
	if err != nil {
		t.Fatalf("expected png upload to succeed: %v", err)
	}
	if !strings.HasPrefix(name, "/profile/upload/") || !strings.HasSuffix(name, ".png") {
		t.Fatalf("unexpected stored path: %s", name)
	}
}

func TestSaveUploadRejectsMismatchedMagic(t *testing.T) {
	svc := &FileService{root: t.TempDir()}
	_, _, _, err := svc.SaveUpload("fake.png", 8, strings.NewReader("<html></html>"))
	if err == nil {
		t.Fatal("expected mismatched image content to be rejected")
	}
}
