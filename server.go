// Учебный статический сервер для лабораторной 1. Запуск: go run .   (откройте http://localhost:3000)
package main

import (
	"compress/gzip"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	cacheControlHTML      = "no-cache"
	cacheControlImmutable = "public, max-age=31536000, immutable"
)

// Пул gzip-писателей: переиспользование убирает аллокации компрессора на каждый запрос.
var gzipWriterPool = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

func clientAcceptsGzip(activeRequest *http.Request) bool {
	return strings.Contains(strings.ToLower(activeRequest.Header.Get("Accept-Encoding")), "gzip")
}

// Решение о сжатии — по расширению URL (до обращения к FileServer).
// Каталоги ("/", ".../") и пути без расширения отдаются как index.html, т.е. текстовые.
func compressibleExtension(requestPath string) bool {
	normalizedPath := strings.ToLower(requestPath)
	if strings.HasSuffix(normalizedPath, "/") {
		return true
	}
	switch path.Ext(normalizedPath) {
	case "",
		".html", ".htm",
		".css",
		".js", ".mjs", ".cjs",
		".svg",
		".json":
		return true
	default:
		return false
	}
}

func cacheControlForPath(requestPath string) string {
	normalizedPath := strings.ToLower(requestPath)
	if strings.HasSuffix(normalizedPath, "/") {
		return cacheControlHTML
	}
	switch path.Ext(path.Base(normalizedPath)) {
	case "", ".html", ".htm":
		return cacheControlHTML
	default:
		return cacheControlImmutable
	}
}

// Финальная проверка — по фактическому Content-Type, выставленному FileServer
// (ServeContent ставит его до WriteHeader, так что здесь он уже доступен).
// Изображения (image/webp, image/jpeg, ...) сюда не попадают — их пропускаем как есть.
func compressibleContentType(contentTypeHeader string) bool {
	mediaType, _, _ := strings.Cut(contentTypeHeader, ";")
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "text/html",
		"text/css",
		"text/javascript", "application/javascript",
		"application/json",
		"image/svg+xml",
		"text/plain", "text/xml", "application/xml":
		return true
	default:
		return false
	}
}

// Обёртка над ResponseWriter: включает gzip «на лету».
// Range (206), 304/204 и несжимаемые Content-Type проходят мимо компрессора,
// поэтому семантика FileServer (ETag, Content-Range, Content-Type) не ломается.
type gzipResponseWriter struct {
	http.ResponseWriter
	gzipWriter    *gzip.Writer
	pathExtension string
	compressing   bool
	headerSent    bool
}

func (wrappedWriter *gzipResponseWriter) WriteHeader(statusCode int) {
	if wrappedWriter.headerSent {
		return
	}
	wrappedWriter.headerSent = true
	if statusCode != http.StatusOK || !wrappedWriter.compressing {
		wrappedWriter.compressing = false
		wrappedWriter.ResponseWriter.WriteHeader(statusCode)
		return
	}
	responseContentType := wrappedWriter.Header().Get("Content-Type")
	if responseContentType == "" && wrappedWriter.pathExtension != "" {
		responseContentType = mime.TypeByExtension(wrappedWriter.pathExtension)
	}
	if responseContentType != "" && !compressibleContentType(responseContentType) {
		wrappedWriter.compressing = false
		wrappedWriter.ResponseWriter.WriteHeader(statusCode)
		return
	}
	// Длина сжатого тела заранее неизвестна — отдаём через chunked.
	wrappedWriter.Header().Del("Content-Length")
	wrappedWriter.Header().Set("Content-Encoding", "gzip")
	wrappedWriter.ResponseWriter.WriteHeader(statusCode)
}

func (wrappedWriter *gzipResponseWriter) Write(responseBody []byte) (int, error) {
	if !wrappedWriter.headerSent {
		wrappedWriter.WriteHeader(http.StatusOK)
	}
	if !wrappedWriter.compressing {
		return wrappedWriter.ResponseWriter.Write(responseBody)
	}
	return wrappedWriter.gzipWriter.Write(responseBody)
}

func (wrappedWriter *gzipResponseWriter) Flush() {
	if !wrappedWriter.headerSent {
		wrappedWriter.WriteHeader(http.StatusOK)
	}
	if wrappedWriter.compressing {
		_ = wrappedWriter.gzipWriter.Flush()
	}
	if flusher, ok := wrappedWriter.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func main() {
	files := http.FileServer(http.Dir("public"))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Имитация медленного внешнего сервиса аналитики — оставляем как есть.
		if strings.HasPrefix(r.URL.Path, "/thirdparty/") {
			time.Sleep(1 * time.Second)
		}
		w.Header().Set("Cache-Control", cacheControlForPath(r.URL.Path))
		w.Header().Set("Vary", "Accept-Encoding")

		// gzip только для GET без Range, только если клиент его понимает
		// и только для текстовых расширений.
		// HEAD тоже сжимаем: так `curl -sI` показывает реальный Content-Encoding.
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) ||
			r.Header.Get("Range") != "" ||
			!clientAcceptsGzip(r) ||
			!compressibleExtension(r.URL.Path) {
			files.ServeHTTP(w, r)
			return
		}

		pooledWriter := gzipWriterPool.Get().(*gzip.Writer)
		pooledWriter.Reset(w)
		wrappedWriter := &gzipResponseWriter{
			ResponseWriter: w,
			gzipWriter:     pooledWriter,
			pathExtension:  strings.ToLower(path.Ext(r.URL.Path)),
			compressing:    true,
		}
		files.ServeHTTP(wrappedWriter, r)
		// Close пишет gzip-трейлер в тело ответа — только если сжатие реально включилось.
		// При отказе (304/206/несжимаемый тип) закрывать нельзя: в ответ ушли бы
		// лишние байты gzip-фрейминга при пустом или несжатом теле.
		// Для HEAD тело не пишется, трейлер не нужен (иначе Content-Length станет размером пустого gzip).
		if wrappedWriter.compressing && r.Method != http.MethodHead {
			_ = pooledWriter.Close()
		}
		pooledWriter.Reset(io.Discard)
		gzipWriterPool.Put(pooledWriter)
	})

	log.Println("сайт: http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", handler))
}
