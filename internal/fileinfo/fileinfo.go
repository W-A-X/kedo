// Package fileinfo detects file types and returns a display icon.
package fileinfo

import (
	"mime"
	"path/filepath"
	"strings"
)

// Info holds detected file metadata.
type Info struct {
	Icon     string
	TypeName string
	MIME     string
	Ext      string
}

// IconFor returns icon + type name for a filename and optional content-type.
func IconFor(name, contentType string) Info {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" && contentType != "" {
		// try mime extension
		exts, _ := mime.ExtensionsByType(contentType)
		if len(exts) > 0 {
			ext = exts[0]
		}
	}
	ct := contentType
	if ct == "" {
		ct = mime.TypeByExtension(ext)
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	// normalize
	mainType := ct
	if i := strings.Index(ct, ";"); i >= 0 {
		mainType = strings.TrimSpace(ct[:i])
	}

	icon, typeName := lookup(ext, mainType)
	return Info{Icon: icon, TypeName: typeName, MIME: mainType, Ext: ext}
}

func lookup(ext, mime string) (string, string) {
	// extension first
	switch ext {
	case ".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar":
		return "📦", "Archive"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".ico", ".tiff":
		return "🖼️", "Image"
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm":
		return "🎬", "Video"
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a", ".wma":
		return "🎵", "Audio"
	case ".pdf":
		return "📕", "PDF"
	case ".doc", ".docx", ".odt", ".rtf":
		return "📘", "Document"
	case ".xls", ".xlsx", ".ods", ".csv":
		return "📗", "Spreadsheet"
	case ".ppt", ".pptx", ".odp":
		return "📙", "Presentation"
	case ".txt", ".md", ".markdown", ".log":
		return "📄", "Text"
	case ".json", ".xml", ".yaml", ".yml", ".toml", ".ini", ".conf":
		return "🔧", "Config"
	case ".html", ".htm", ".css", ".js", ".ts", ".jsx", ".tsx", ".vue", ".svelte":
		return "🌐", "Web"
	case ".go", ".py", ".java", ".c", ".cpp", ".h", ".rs", ".rb", ".php", ".sh", ".bash":
		return "💻", "Code"
	case ".exe", ".bin", ".app", ".dmg", ".pkg", ".deb", ".rpm", ".apk":
		return "⚙️", "Executable"
	case ".iso", ".img", ".vmdk", ".qcow2":
		return "💿", "Disk Image"
	case ".ttf", ".otf", ".woff", ".woff2", ".eot":
		return "🔤", "Font"
	case ".sql", ".db", ".sqlite", ".sqlite3":
		return "🗄️", "Database"
	}
	// mime fallback
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "🖼️", "Image"
	case strings.HasPrefix(mime, "video/"):
		return "🎬", "Video"
	case strings.HasPrefix(mime, "audio/"):
		return "🎵", "Audio"
	case strings.HasPrefix(mime, "text/"):
		return "📄", "Text"
	case mime == "application/pdf":
		return "📕", "PDF"
	case strings.Contains(mime, "zip") || strings.Contains(mime, "tar") || strings.Contains(mime, "compressed") || strings.Contains(mime, "archive"):
		return "📦", "Archive"
	case strings.Contains(mime, "json") || strings.Contains(mime, "xml") || strings.Contains(mime, "yaml"):
		return "🔧", "Config"
	}
	return "📁", "File"
}

// DetectFromBytes uses http.DetectContentType-style sniffing on first bytes + name.
func DetectFromBytes(name string, data []byte, contentType string) Info {
	if contentType == "" && len(data) > 0 {
		// basic sniff
		contentType = sniffContentType(data)
	}
	return IconFor(name, contentType)
}

func sniffContentType(data []byte) string {
	// reuse net/http? import cycle avoidance: just call mime type detection via http package not imported here.
	// We'll detect minimal; prefer provided. Use text fallback.
	if len(data) == 0 {
		return ""
	}
	// detect null bytes => binary
	for _, b := range data {
		if b == 0 {
			return "application/octet-stream"
		}
	}
	return "text/plain; charset=utf-8"
}
