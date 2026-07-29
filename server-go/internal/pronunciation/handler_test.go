package pronunciation

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNormalizeLanguage(t *testing.T) {
	for _, language := range []string{"vi", "ja", "en"} {
		got, ok := normalizeLanguage(language)
		if !ok || got != language {
			t.Fatalf("normalizeLanguage(%q) = %q, %v", language, got, ok)
		}
	}
	if _, ok := normalizeLanguage("fr"); ok {
		t.Fatal("unsupported language unexpectedly passed")
	}
}

func TestTranscribeRejectsOversizedAudio(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("audio", "sample.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(make([]byte, maxAudioBytes+(2<<20))); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("language", "vi"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/pronunciation/transcribe", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request

	NewHandler("http://127.0.0.1:1").Transcribe(context)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
}
