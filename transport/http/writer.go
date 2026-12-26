package http

import "net/http"

type interceptingWriter struct {
	http.ResponseWriter
	code        int
	written     int64
	wroteHeader bool
}

func newInterceptingWriter(w http.ResponseWriter) *interceptingWriter {
	return &interceptingWriter{
		ResponseWriter: w,
		code:           http.StatusOK,
	}
}

func (w *interceptingWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.code = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *interceptingWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	w.written += int64(n)
	return n, err
}

// Unwrap exposes the underlying ResponseWriter so http.ResponseController can
// reach optional interfaces such as http.Flusher and http.Hijacker.
func (w *interceptingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
