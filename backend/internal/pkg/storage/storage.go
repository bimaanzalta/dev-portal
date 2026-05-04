package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AllowedExtensions is the set of permitted file extensions (lowercase, with dot).
var AllowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".pdf":  true,
	".txt":  true,
	".log":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".csv":  true,
}

// Service handles local-filesystem file operations for attachments.
type Service struct {
	dir       string
	maxSizeMB int64
}

// SavedFile holds the result of a successful Save call.
type SavedFile struct {
	StoredName   string // filename on disk (e.g. "1700000000000_original.pdf")
	OriginalName string // original filename from the upload
	FilePath     string // absolute path on disk
	FileExt      string // lowercase extension with dot
	MimeType     string
	FileSize     int64
}

func NewService(dir string, maxSizeMB int64) *Service {
	return &Service{dir: dir, maxSizeMB: maxSizeMB}
}

// EnsureDir creates the upload directory if it doesn't exist.
func (s *Service) EnsureDir() error {
	return os.MkdirAll(s.dir, 0755)
}

// ValidateFile checks size and extension before saving.
func (s *Service) ValidateFile(header *multipart.FileHeader) error {
	if header.Size > s.maxSizeMB*1024*1024 {
		return fmt.Errorf("file %q exceeds the %dMB size limit", header.Filename, s.maxSizeMB)
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedExtensions[ext] {
		return fmt.Errorf("file type %q is not allowed", ext)
	}
	return nil
}

// Save writes the uploaded file to disk and returns metadata about it.
func (s *Service) Save(header *multipart.FileHeader) (*SavedFile, error) {
	if err := s.EnsureDir(); err != nil {
		return nil, fmt.Errorf("could not create upload directory: %w", err)
	}

	src, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("could not open uploaded file: %w", err)
	}
	defer src.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	// Use a timestamp-based name to avoid collisions; never expose the path to clients.
	storedName := fmt.Sprintf("%d_%s", time.Now().UnixMilli(), sanitizeName(header.Filename))
	filePath := filepath.Join(s.dir, storedName)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not create file on disk: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, src)
	if err != nil {
		os.Remove(filePath) // clean up partial write
		return nil, fmt.Errorf("could not write file: %w", err)
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	return &SavedFile{
		StoredName:   storedName,
		OriginalName: header.Filename,
		FilePath:     filePath,
		FileExt:      ext,
		MimeType:     mimeType,
		FileSize:     written,
	}, nil
}

// Open returns a ReadCloser for streaming the file to the client.
func (s *Service) Open(storedName string) (io.ReadCloser, int64, error) {
	filePath := filepath.Join(s.dir, storedName)
	f, err := os.Open(filePath)
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}

// Delete removes the stored file from disk. Missing file is not an error.
func (s *Service) Delete(storedName string) error {
	filePath := filepath.Join(s.dir, storedName)
	err := os.Remove(filePath)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// sanitizeName strips directory separators from the original filename so it
// cannot be used to escape the upload directory.
func sanitizeName(name string) string {
	name = filepath.Base(name)
	// Replace any remaining unsafe characters with underscores.
	var b strings.Builder
	for _, r := range name {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
