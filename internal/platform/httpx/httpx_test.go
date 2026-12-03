package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JUNAID-KT/mtums/internal/platform/apperror"
)

func TestParsePage(t *testing.T) {
	tests := []struct {
		query    string
		wantPage int
		wantSize int
		wantErr  bool
	}{
		{"", 1, DefaultPageSize, false},
		{"page=3&page_size=50", 3, 50, false},
		{"page=0", 0, 0, true},
		{"page_size=101", 0, 0, true},
		{"page=abc", 0, 0, true},
	}
	for _, tc := range tests {
		r := httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
		p, err := ParsePage(r)
		if tc.wantErr {
			if !apperror.Is(err, apperror.KindValidation) {
				t.Errorf("%q: want validation error, got %v", tc.query, err)
			}
			continue
		}
		if err != nil || p.Page != tc.wantPage || p.PageSize != tc.wantSize {
			t.Errorf("%q: got %+v, %v", tc.query, p, err)
		}
	}
}

func TestNewListTotals(t *testing.T) {
	l := NewList[int](nil, Page{Page: 1, PageSize: 20}, 41)
	if l.Meta.TotalPages != 3 || l.Data == nil {
		t.Fatalf("unexpected list: %+v", l)
	}
}

type sample struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required,min=2"`
}

func TestDecodeValidation(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"bad","name":"a"}`))
	var s sample
	err := Decode(r, &s)
	var ae *apperror.Error
	if !errors.As(err, &ae) || ae.Kind != apperror.KindValidation {
		t.Fatalf("want validation error, got %v", err)
	}
	if _, ok := ae.Details["email"]; !ok {
		t.Errorf("expected email detail, got %v", ae.Details)
	}
	if _, ok := ae.Details["name"]; !ok {
		t.Errorf("expected name detail, got %v", ae.Details)
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"a@b.co","name":"ab","x":1}`))
	var s sample
	if err := Decode(r, &s); !apperror.Is(err, apperror.KindValidation) {
		t.Fatalf("want validation error, got %v", err)
	}
}

func TestErrorEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	Error(w, r, apperror.NotFound("user not found"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	var body ErrorBody
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "not_found" || body.Error.Message != "user not found" {
		t.Errorf("unexpected body %+v", body)
	}
}

func TestErrorHidesInternalDetails(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	Error(w, r, errors.New("pq: secret connection string leaked"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret") {
		t.Fatal("internal error details leaked to client")
	}
}
