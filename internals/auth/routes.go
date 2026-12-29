package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Plumfield-Library/orchard/internals/types"

	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"

	"github.com/go-chi/chi/v5"
)

var ErrNoCookieFound = errors.New("no cookie found")

type TokenRequest struct {
	Email string `json:"email"`
}

// GET
// me Validates the current session cookie and returns the patron's profile. If the patron's credentials are have changed (ie, holds abilty is revoked), the handler will force a logout to refresh.
func me(w http.ResponseWriter, r *http.Request, cfg constants.Secrets, auth Auth, admin bool) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	// 	if r.Method != "GET" {
	// 		http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
	// 		return
	//
	// 	}
	var tokenStr string
	err := parseCookie(r, &tokenStr)
	if err == nil {

		claims, err := ValidateToken(tokenStr, auth, cfg)
		if err != nil {
			slog.Error("error validating token", "err", err)

			if errors.Is(err, ErrUserLackingPermissions) || errors.Is(err, db.ErrPatronDoesNotExist) ||
				errors.Is(err, db.ErrUserDoesNotExist) {
				cookie := &http.Cookie{
					Name:     constants.SessionCookieName,
					Value:    "",
					Path:     "/",
					Domain:   constants.SessionCookieDomain,
					MaxAge:   -1,
					Expires:  time.Unix(0, 0),
					HttpOnly: true,
				}
				http.SetCookie(w, cookie)
				if errors.Is(err, db.ErrPatronDoesNotExist) {
					http.Error(w, "Patron does not exist", http.StatusUnauthorized)

				} else if errors.Is(err, db.ErrUserDoesNotExist) {
					http.Error(w, "User does not exist", http.StatusUnauthorized)
				} else {
					http.Error(w, "User is lacking the currently requested permissions", http.StatusUnauthorized)
				}

				return
			}
			http.Error(w, "An unexpected error occurred", http.StatusInternalServerError)
			return
		}
		if claims.User.IsAdmin != admin {
			http.Error(w, "Incorrect session type", http.StatusBadRequest)
		}
		body := claims.User
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(body); err != nil {

			http.Error(w, "Failed to generate JSON response", http.StatusInternalServerError)
			return
		}
		return
	}
	slog.Error("unable to parse cookie", "err", err)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)

}

// POST
func requestToken(w http.ResponseWriter, r *http.Request, cfg constants.Secrets, admin bool) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	defer r.Body.Close()
	var user TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	token, err := GenerateMagicLinkToken(user.Email, cfg.JWTtoken.RevealBytes())
	if err != nil {
		http.Error(w, "An unexpected error occurred", http.StatusInternalServerError)
		return
	}
	var url string
	switch admin {
	case true:
		url = fmt.Sprintf("http://localhost:5173/auth/magic-link/verify/admin?token=%s", token)
	case false:
		url = fmt.Sprintf("http://localhost:5173/auth/magic-link/verify/patron?token=%s", token)
	}

	go SendMagicLink(user.Email, url, cfg)

	w.WriteHeader(http.StatusOK)

}

// verify is a http handler. It takes the token from the request params and runs it through the verification flow. If the token checks out, it writes a session cookie to the request, and then returns 200 with a body matching that of /auth/me
//
// GET
func verify(w http.ResponseWriter, r *http.Request, auth Auth, cfg constants.Secrets) {
	// if r.Method != "GET" {
	// 	http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
	// 	return
	// }
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	params := r.URL.Query()
	token := params.Get("token")
	if token == "" {
		http.Error(w, "Missing token parameter", http.StatusBadRequest)
		return
	}
	client := db.Init(cfg)
	defer client.Close()
	cookie, user, err := IssueToken(auth, token, client, cfg)
	if err != nil {
		if errors.Is(err, ErrInvalidToken) {
			http.Error(w, "Invalid token", http.StatusBadRequest)
			return
		}
		if errors.Is(err, db.ErrPatronDoesNotExist) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Now().Add(SessionExpTime),
		Name:     constants.SessionCookieName,
		Value:    cookie,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Domain:   constants.SessionCookieDomain,
	})
	if err := json.NewEncoder(w).Encode(user); err != nil {
		// should never fail, just in case.
		http.Error(w, "Failed to generate JSON response", http.StatusInternalServerError)
		return
	}

	// write cookie after json works
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Now().Add(SessionExpTime),
		Name:     constants.SessionCookieName,
		Value:    cookie,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Domain:   constants.SessionCookieDomain,
	})

}

func logOut(w http.ResponseWriter, r *http.Request) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	cookie := &http.Cookie{
		Name:     constants.SessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   constants.SessionCookieDomain,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
}

type ctxKey int

const claimsKey ctxKey = iota

func AuthContext(auth Auth, cfg constants.Secrets) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(constants.SessionCookieName)
			if err != nil {
				// http.ErrNoCookie: anonymous request, carry on
				next.ServeHTTP(w, r)
				return
			}

			claims, err := ValidateToken(cookie.Value, auth, cfg)

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
func ClaimsFromContext(ctx context.Context) (*types.CustomClaims, bool) {
	claims, ok := ctx.Value(claimsKey).(*types.CustomClaims)
	return claims, ok && claims != nil
}

func parseCookie(r *http.Request, target *string) error {

	cookie, err := r.Cookie(constants.SessionCookieName)
	if err == nil {
		*target = cookie.Value
		return nil
	}
	return err
}

func Router(cfg constants.Secrets, d *db.DB) *chi.Mux {
	authRouter := chi.NewRouter()
	authRouter.Get("/patron/me", func(w http.ResponseWriter, r *http.Request) {
		var auth Auth = &db.PatronStore{DB: d}
		me(w, r, cfg, auth, false)
	})
	authRouter.Get("/admin/me", func(w http.ResponseWriter, r *http.Request) {
		var auth Auth = &db.AdminStore{DB: d}
		me(w, r, cfg, auth, true)
	})
	authRouter.Post("/logout", logOut)

	authRouter.Get("/magic-link/verify/patron", func(w http.ResponseWriter, r *http.Request) {
		var auth Auth = &db.PatronStore{DB: d}
		verify(w, r, auth, cfg)
	})
	authRouter.Get("/magic-link/verify/admin", func(w http.ResponseWriter, r *http.Request) {
		var auth Auth = &db.AdminStore{DB: d}
		verify(w, r, auth, cfg)
	})
	authRouter.Post("/magic-link/request/patron", func(w http.ResponseWriter, r *http.Request) {
		requestToken(w, r, cfg, false)
	})
	authRouter.Post("/magic-link/request/admin", func(w http.ResponseWriter, r *http.Request) {
		requestToken(w, r, cfg, true)
	})
	return authRouter
}
