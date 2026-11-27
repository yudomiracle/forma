package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func (a *API) storeUpload(ctx context.Context, name string, file io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		return err
	}
	if len(data) > maxUploadSize {
		return errors.New("image exceeds upload limit")
	}
	_, err = a.uploadsDB.Exec(ctx, `INSERT INTO uploaded_images (name, content_type, data) VALUES ($1, $2, $3)`,
		name, http.DetectContentType(data), data)
	return err
}

func (a *API) serveStoredUpload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !uploadNameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	var data []byte
	var contentType string
	var modified time.Time
	err := a.uploadsDB.QueryRow(r.Context(), `SELECT data, content_type, created_at FROM uploaded_images WHERE name = $1`, name).
		Scan(&data, &contentType, &modified)
	if errors.Is(err, pgx.ErrNoRows) {
		data, err = seedFS.ReadFile("seed/" + name)
		contentType = "image/jpeg"
	}
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("read stored upload: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, name, modified, bytes.NewReader(data))
}

func importUploads(ctx context.Context, db *pgxpool.Pool, archive io.Reader) (int, error) {
	gz, err := gzip.NewReader(archive)
	if err != nil {
		return 0, err
	}
	defer gz.Close()
	files := tar.NewReader(gz)
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	inserted, matched := 0, 0
	for {
		entry, err := files.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		name := strings.TrimPrefix(entry.Name, "./")
		if entry.Typeflag != tar.TypeReg || !uploadNameRe.MatchString(name) {
			continue
		}
		if entry.Size <= 0 || entry.Size > maxUploadSize {
			return 0, fmt.Errorf("invalid size for %s", name)
		}
		data, err := io.ReadAll(files)
		if err != nil {
			return 0, err
		}
		contentType := http.DetectContentType(data)
		if ext, ok := imageExt(contentType); !ok || ext != path.Ext(name) {
			return 0, fmt.Errorf("invalid image format for %s", name)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO uploaded_images (name, content_type, data) VALUES ($1, $2, $3)
			ON CONFLICT (name) DO NOTHING`, name, contentType, data)
		if err != nil {
			return 0, err
		}
		inserted += int(tag.RowsAffected())
		matched++
	}
	if _, err := io.Copy(io.Discard, gz); err != nil {
		return 0, err
	}
	if matched == 0 {
		return 0, errors.New("no FORMA images found in the archive")
	}
	return inserted, tx.Commit(ctx)
}
