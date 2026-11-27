package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxUploadSize = 5 << 20 // 5 МБ

// imageExt определяет расширение по типу, найденному в самом файле.
func imageExt(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	}
	return "", false
}

// newUUID создает случайный идентификатор (UUID версии 4) для имени файла.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// POST /api/admin/uploads
// multipart/form-data, поле "file": jpg, png или webp до 5 МБ.
func (a *API) adminUpload(w http.ResponseWriter, r *http.Request) {
	// Общие таймауты сервера (5 и 10 секунд) малы для загрузки файла,
	// поэтому для этого запроса продлеваем их.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(60 * time.Second))
	_ = rc.SetWriteDeadline(time.Now().Add(60 * time.Second))

	// лимит на всё тело: файл плюс служебные части multipart
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "file is too large")
			return
		}
		writeValidation(w, map[string]string{"file": "invalid_format"})
		return
	}
	defer r.MultipartForm.RemoveAll() // удаляет временные файлы

	file, header, err := r.FormFile("file")
	if err != nil {
		writeValidation(w, map[string]string{"file": "required"})
		return
	}
	defer file.Close()

	if header.Size > maxUploadSize {
		writeError(w, http.StatusRequestEntityTooLarge, "file is too large")
		return
	}

	// Тип определяем по первым байтам файла, а не по имени или заголовку,
	// которые клиент может подделать.
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	ext, ok := imageExt(http.DetectContentType(head[:n]))
	if !ok {
		writeError(w, http.StatusUnsupportedMediaType, "only jpg, png and webp are allowed")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		log.Printf("upload seek error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	id, err := newUUID()
	if err != nil {
		log.Printf("upload uuid error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	name := id + ext
	if a.uploadsDB != nil {
		if err := a.storeUpload(r.Context(), name, file); err != nil {
			log.Printf("store upload: %v", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"image_url": "/uploads/" + name})
		return
	}
	path := filepath.Join(a.uploadsDir, name)

	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		log.Printf("upload create file error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		dst.Close()
		os.Remove(path)
		log.Printf("upload write error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := dst.Close(); err != nil {
		os.Remove(path)
		log.Printf("upload close error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"image_url": "/uploads/" + name})
}

// ---------- раздача файлов ----------

// noListFS запрещает показ списка файлов папки: для каталогов отвечает "не найдено".
type noListFS struct {
	fs http.FileSystem
}

func (n noListFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if st.IsDir() {
		f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}

// uploadsHandler отдает загруженные файлы по адресу /uploads/<имя>.
func uploadsHandler(dir string) http.Handler {
	files := http.FileServer(noListFS{http.Dir(dir)})
	return http.StripPrefix("/uploads/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// браузер не должен "угадывать" тип файла по содержимому
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		files.ServeHTTP(w, r)
	}))
}

// ---------- удаление ненужных файлов ----------

// Удалять разрешено только файлы с именами, которые создаем мы сами (uuid и расширение).
// Так значение image_url из запроса не может указать на посторонний файл.
var uploadNameRe = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp)$`)

// removeImage удаляет файл картинки, если на него больше не ссылается ни один товар.
func (a *API) removeImage(ctx context.Context, imageURL string) {
	if a.uploadsDB != nil {
		return // сохранённый контент лендинга тоже может ссылаться на изображение
	}
	name, ok := strings.CutPrefix(imageURL, "/uploads/")
	if !ok || !uploadNameRe.MatchString(name) {
		return
	}

	inUse, err := a.products.ImageInUse(ctx, imageURL)
	if err != nil {
		log.Printf("remove image: check usage error: %v", err)
		return
	}
	if inUse {
		return
	}

	err = os.Remove(filepath.Join(a.uploadsDir, name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("remove image error: %v", err)
	}
}
