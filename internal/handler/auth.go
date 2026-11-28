package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

func (a *App) loginForm(w http.ResponseWriter, r *http.Request) {
	a.renderLogin(w, r, "")
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || !a.sessions.ValidateLoginCSRF(r, r.FormValue("csrf")) {
		http.Error(w, "Permintaan tidak valid. Muat ulang halaman dan coba lagi.", http.StatusForbidden)
		return
	}
	user, err := a.auth.Authenticate(r.Context(), r.FormValue("username"), r.FormValue("password"))
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) || errors.Is(err, sql.ErrNoRows) {
			a.renderLogin(w, r, "Username atau password tidak sesuai.")
			return
		}
		log.Printf("autentikasi gagal: %v", err)
		http.Error(w, "Autentikasi sedang tidak tersedia.", http.StatusInternalServerError)
		return
	}
	if _, err := a.sessions.Set(w, user); err != nil {
		http.Error(w, "Gagal membuat sesi login.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.sessions.Clear(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
