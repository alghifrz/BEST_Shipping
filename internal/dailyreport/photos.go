package dailyreport

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

type PhotoDTO struct {
	ID           string `json:"id"`
	OriginalName string `json:"original_name"`
	ContentType  string `json:"content_type"`
	SizeBytes    int64  `json:"size_bytes"`
	URL          string `json:"url"`
}

func (s *Service) SetUploadDir(dir string) {
	s.uploadDir = dir
}

func (s *Service) ListPhotos(ctx context.Context, actor auth.Principal, reportID string) ([]PhotoDTO, error) {
	if _, err := s.Get(ctx, actor, reportID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListDailyReportPhotos(ctx, reportID)
	if err != nil {
		return nil, err
	}
	out := make([]PhotoDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, PhotoDTO{
			ID: r.ID, OriginalName: r.OriginalName, ContentType: r.ContentType,
			SizeBytes: r.SizeBytes, URL: photoURL(reportID, r.ID),
		})
	}
	return out, nil
}

func (s *Service) AddPhoto(ctx context.Context, actor auth.Principal, reportID, originalName, contentType string, r io.Reader, size int64) (PhotoDTO, error) {
	detail, err := s.Get(ctx, actor, reportID)
	if err != nil {
		return PhotoDTO{}, err
	}
	if actor.Role == auth.RoleKKM && !contains(actor.VesselIDs, detail.VesselID) {
		return PhotoDTO{}, ErrForbidden
	}
	if contentType == "" {
		contentType = mime.TypeByExtension(filepath.Ext(originalName))
	}
	if !allowedImage(contentType) {
		return PhotoDTO{}, fmt.Errorf("%w: hanya gambar JPEG/PNG/WebP", ErrValidation)
	}
	if size <= 0 || size > 8<<20 {
		return PhotoDTO{}, fmt.Errorf("%w: ukuran foto maks 8 MB", ErrValidation)
	}
	key, abs, err := s.newStorageKey(reportID, contentType)
	if err != nil {
		return PhotoDTO{}, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return PhotoDTO{}, err
	}
	f, err := os.Create(abs)
	if err != nil {
		return PhotoDTO{}, err
	}
	defer f.Close()
	written, err := io.Copy(f, io.LimitReader(r, 8<<20+1))
	if err != nil {
		_ = os.Remove(abs)
		return PhotoDTO{}, err
	}
	if written > 8<<20 {
		_ = os.Remove(abs)
		return PhotoDTO{}, fmt.Errorf("%w: ukuran foto maks 8 MB", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		_ = os.Remove(abs)
		return PhotoDTO{}, err
	}
	row, err := q.InsertDailyReportPhoto(ctx, InsertDailyReportPhotoParams{
		DailyReportID: reportID,
		StorageKey:    key,
		OriginalName:  strings.TrimSpace(originalName),
		ContentType:   contentType,
		SizeBytes:     written,
	})
	if err != nil {
		_ = os.Remove(abs)
		return PhotoDTO{}, err
	}
	return PhotoDTO{
		ID: row.ID, OriginalName: row.OriginalName, ContentType: row.ContentType,
		SizeBytes: row.SizeBytes, URL: photoURL(reportID, row.ID),
	}, nil
}

func (s *Service) OpenPhoto(ctx context.Context, actor auth.Principal, reportID, photoID string) (absPath, contentType, name string, err error) {
	if _, err := s.Get(ctx, actor, reportID); err != nil {
		return "", "", "", err
	}
	q, err := s.q(s.db)
	if err != nil {
		return "", "", "", err
	}
	row, err := q.GetDailyReportPhoto(ctx, photoID)
	if err != nil {
		return "", "", "", ErrNotFound
	}
	if row.DailyReportID != reportID {
		return "", "", "", ErrNotFound
	}
	abs := filepath.Join(s.uploadRoot(), filepath.FromSlash(row.StorageKey))
	return abs, row.ContentType, row.OriginalName, nil
}

func (s *Service) uploadRoot() string {
	if s.uploadDir != "" {
		return s.uploadDir
	}
	return "data/uploads"
}

func (s *Service) newStorageKey(reportID, contentType string) (key, abs string, err error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", err
	}
	ext := ".bin"
	switch contentType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	}
	key = filepath.ToSlash(filepath.Join(reportID, hex.EncodeToString(b[:])+ext))
	abs = filepath.Join(s.uploadRoot(), filepath.FromSlash(key))
	return key, abs, nil
}

func allowedImage(ct string) bool {
	switch strings.ToLower(ct) {
	case "image/jpeg", "image/png", "image/webp":
		return true
	default:
		return false
	}
}

func photoURL(reportID, photoID string) string {
	return fmt.Sprintf("/api/daily-reports/%s/photos/%s", reportID, photoID)
}
