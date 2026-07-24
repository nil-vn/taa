package httpx

import (
	"bytes"
	"net/http"
)

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (recorder *responseRecorder) Unwrap() http.ResponseWriter {
	return recorder.ResponseWriter
}

func (recorder *responseRecorder) WriteHeader(status int) {
	if recorder.status != 0 {
		return
	}
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *responseRecorder) Write(body []byte) (int, error) {
	if recorder.status == 0 {
		recorder.WriteHeader(http.StatusOK)
	}
	written, err := recorder.ResponseWriter.Write(body)
	recorder.bytes += written
	return written, err
}

func (recorder *responseRecorder) statusCode() int {
	if recorder.status == 0 {
		return http.StatusOK
	}
	return recorder.status
}

// bufferedResponseWriter holds a complete handler response until the recovery
// boundary knows the handler returned without panicking. It deliberately does
// not expose Flush, Hijack or Unwrap because those operations would make a
// partial response externally visible before the request outcome is known.
type bufferedResponseWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newBufferedResponseWriter(response http.ResponseWriter) *bufferedResponseWriter {
	return &bufferedResponseWriter{header: response.Header().Clone()}
}

func (buffer *bufferedResponseWriter) Header() http.Header {
	return buffer.header
}

func (buffer *bufferedResponseWriter) WriteHeader(status int) {
	if buffer.status != 0 {
		return
	}
	if status < 100 || status > 999 {
		panic("invalid HTTP status code")
	}
	buffer.status = status
}

func (buffer *bufferedResponseWriter) Write(body []byte) (int, error) {
	if buffer.status == 0 {
		buffer.status = http.StatusOK
	}
	return buffer.body.Write(body)
}

func (buffer *bufferedResponseWriter) commit(response http.ResponseWriter) {
	destination := response.Header()
	clear(destination)
	for name, values := range buffer.header {
		destination[name] = append([]string(nil), values...)
	}

	status := buffer.status
	if status == 0 {
		status = http.StatusOK
	}
	response.WriteHeader(status)
	if buffer.body.Len() > 0 {
		_, _ = response.Write(buffer.body.Bytes())
	}
}
