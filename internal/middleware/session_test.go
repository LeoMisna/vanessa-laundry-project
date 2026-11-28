package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

func TestSignedSessionRoundTripAndTamperRejection(t *testing.T) {
	manager := NewSessionManager([]byte(strings.Repeat("x", 32)), false)
	response := httptest.NewRecorder()
	if _, err := manager.Set(response, model.User{ID: 7, Name: "Pemilik", Username: "owner"}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookie {
			request.AddCookie(cookie)
		}
	}
	session, ok := manager.Get(request)
	if !ok || session.User.ID != 7 || session.User.Username != "owner" {
		t.Fatalf("session valid tidak dapat dibaca: %+v, %v", session, ok)
	}
	tampered := httptest.NewRequest("GET", "/", nil)
	tampered.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tampered"})
	if _, ok := manager.Get(tampered); ok {
		t.Fatal("session yang diubah harus ditolak")
	}
}

func TestLoginCSRFRequiresMatchingCookieAndFormValue(t *testing.T) {
	manager := NewSessionManager([]byte(strings.Repeat("x", 32)), false)
	response := httptest.NewRecorder()
	token, err := manager.NewLoginCSRF(response)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/login", nil)
	request.AddCookie(response.Result().Cookies()[0])
	if !manager.ValidateLoginCSRF(request, token) {
		t.Fatal("token CSRF yang cocok harus diterima")
	}
	if manager.ValidateLoginCSRF(request, "different") {
		t.Fatal("token CSRF yang tidak cocok harus ditolak")
	}
}
