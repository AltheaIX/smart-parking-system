package sse

import (
	"backend/internal/domain"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteMsg_StructType(t *testing.T) {
	rec := httptest.NewRecorder()
	rc := http.NewResponseController(rec)

	structType := domain.Message{
		BayID:  "A1",
		Status: "occupied",
	}

	writeMsg(rec, rc, "message", structType)

	if !rec.Flushed {
		t.Fatal("expected ResponseController.Flush() to flush the ResponseRecorder")
	}

	want := "event:message\ndata:{\"bay_id\":\"A1\",\"status\":\"occupied\"}\n\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("rec.Body.String() = %q, want %q", got, want)
	}
}

func TestWriteMsg_ByteType(t *testing.T) {
	rec := httptest.NewRecorder()
	rc := http.NewResponseController(rec)

	structType := domain.Message{
		BayID:  "A1",
		Status: "occupied",
	}

	data, err := json.Marshal(structType)
	if err != nil {
		t.Fatal(err)
	}

	writeMsg(rec, rc, "snapshot", data)
	if !rec.Flushed {
		t.Fatal("expected ResponseController.Flush() to flush the ResponseRecorder")
	}

	want := "event:snapshot\ndata:{\"bay_id\":\"A1\",\"status\":\"occupied\"}\n\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("rec.Body.String() = %q, want %q", got, want)
	}
}
