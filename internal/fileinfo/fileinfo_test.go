package fileinfo

import "testing"

func TestIconFor(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		wantExt     string
		wantType    string
	}{
		{"a.zip", "", ".zip", "Archive"},
		{"a.png", "", ".png", "Image"},
		{"a.mp4", "", ".mp4", "Video"},
		{"a.go", "", ".go", "Code"},
		{"a.txt", "", ".txt", "Text"},
		{"a.bin", "", ".bin", "Executable"},
		{"a.unknown", "", ".unknown", "File"},
		{"noext", "application/octet-stream", "", "File"},
		{"noext", "image/png", "", "Image"},
		{"a.gz", "application/gzip", ".gz", "Archive"},
	}
	for _, c := range cases {
		info := IconFor(c.name, c.contentType)
		if info.Ext != c.wantExt {
			t.Errorf("IconFor(%q).Ext = %q, want %q", c.name, info.Ext, c.wantExt)
		}
		if info.TypeName != c.wantType {
			t.Errorf("IconFor(%q).TypeName = %q, want %q", c.name, info.TypeName, c.wantType)
		}
	}
}

func TestIconForMIME(t *testing.T) {
	info := IconFor("x", "text/html; charset=utf-8")
	if info.TypeName != "Text" {
		t.Errorf("text/html = %q, want Text", info.TypeName)
	}
}

func TestDetectFromBytes(t *testing.T) {
	// text data, no name extension
	info := DetectFromBytes("f", []byte("hello world"), "")
	if info.TypeName != "Text" {
		t.Errorf("text data = %q, want Text", info.TypeName)
	}
	if info.Ext != "" {
		t.Errorf("text data ext = %q, want empty", info.Ext)
	}
	// binary data (null byte)
	info = DetectFromBytes("f", []byte{0x00, 0x01, 0x02}, "")
	if info.TypeName != "File" {
		t.Errorf("binary data = %q, want File", info.TypeName)
	}
	// explicit content type preserved
	info = DetectFromBytes("f", nil, "image/png")
	if info.TypeName != "Image" {
		t.Errorf("explicit ct = %q, want Image", info.TypeName)
	}
}
