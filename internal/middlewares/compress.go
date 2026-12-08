package middlewares

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
)

type gzipWriter struct {
	http.ResponseWriter
	w io.Writer
}

// Write записывает сжатые данные в базовый io.Writer.
func (gw gzipWriter) Write(b []byte) (int, error) {
	return gw.w.Write(b)
}

// WithCompress сжимает тело HTTP-ответа в формате gzip, если клиент поддерживает такое кодирование.
func WithCompress(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer gz.Close()

		w.Header().Set("Content-Encoding", "gzip")
		next.ServeHTTP(gzipWriter{ResponseWriter: w, w: gz}, r)
	})
}

// WithDecompress распаковывает тело входящего HTTP-запроса, если оно сжато в формате gzip.
func WithDecompress(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") == "gzip" {
			gzReader, err := gzip.NewReader(r.Body)
			if err != nil {
				http.Error(w, "Failed to decompress request body", http.StatusBadRequest)
				return
			}
			defer gzReader.Close()

			r.Body = gzReader
		}

		next.ServeHTTP(w, r)
	})
}
