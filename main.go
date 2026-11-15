package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"library-catalog/internals/auth"
	"library-catalog/internals/dbclient"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/metalblueberry/console"
	"github.com/raystack/salt/server/spa"
)

//go:embed all:frontend/dist
var content embed.FS

var SessionCookieName = "plumfield-session"
var MagicLinkCookieName = "plumfield-magic-link"
var SessionCookieDomain = "localhost"
var DatabaseURL = "catalog.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
var ErrNoCookieFound = errors.New("no cookie found")

type TokenRequest struct {
	Email string `json:"email"`
}

// helloWorld is a simple function demonstrating each part of the request cycle.
func helloWorld(w http.ResponseWriter, r *http.Request) {
	var cookie string
	if err := parseCookie(r, &cookie); err != nil {
		w.Write([]byte("Missing Cookie"))
		return
	}
	client, err := dbclient.New(DatabaseURL)
	if err != nil {
		w.Write([]byte("Server error"))
		return
	}
	patron := authMiddleware(cookie, *client)
	if patron == nil {
		w.Write([]byte("Not authorized"))
		return
	}
	msg := fmt.Sprintf("Hello %s!", patron.FirstName)
	w.Write([]byte(msg))
}

// GET
// me Validates the current session cookie and returns the patron's profile. If the patron's credentials are have changed (ie, holds abilty is revoked), the handler will force a logout to refresh.
func me(w http.ResponseWriter, r *http.Request) {
	// 	if r.Method != "GET" {
	// 		http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
	// 		return
	//
	// 	}
	var tokenStr string
	if err := parseCookie(r, &tokenStr); err == nil {
		client, err := dbclient.New(DatabaseURL)
		if err != nil {
			console.Error(err.Error())
			http.Error(w, "An unexpected error occurred", http.StatusInternalServerError)
			return
		}

		claims, err := auth.ValidateToken(tokenStr, *client)
		if err != nil {
			console.Error(err.Error())
			if errors.Is(err, auth.ErrPatronLackingPermissions) || errors.Is(err, dbclient.ErrPatronDoesNotExist) {
				cookie := &http.Cookie{
					Name:     SessionCookieName,
					Value:    "",
					Path:     "/",
					Domain:   SessionCookieDomain,
					MaxAge:   -1,
					Expires:  time.Unix(0, 0),
					HttpOnly: true,
				}
				http.SetCookie(w, cookie)
				if errors.Is(err, dbclient.ErrPatronDoesNotExist) {
					http.Error(w, "Patron does not exist", http.StatusUnauthorized)
				} else {
					http.Error(w, "Patron is lacking the currently requested permissions", http.StatusUnauthorized)
				}

				return
			}
			http.Error(w, "An unexpected error occurred", http.StatusInternalServerError)
			return
		}
		body := claims.Patron
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(body); err != nil {
			console.Error(err.Error())
			http.Error(w, "Failed to generate JSON response", http.StatusInternalServerError)
			return
		}
		return
	}
	http.Error(w, "Unauthorized", http.StatusUnauthorized)

}

// POST
func requestToken(w http.ResponseWriter, r *http.Request) {

	// if r.Method != "POST" {
	// 	http.Error(w, "Only POST is allowed", http.StatusMethodNotAllowed)
	// 	return
	// }
	defer r.Body.Close()
	var user TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	token, err := auth.IssueMagicLinkToken(user.Email)
	if err != nil {
		http.Error(w, "An unexpected error occurred", http.StatusInternalServerError)
		return
	}
	query := fmt.Sprintf("?token=%s", token)

	// TODO replace with email flow
	console.Log(query)

	w.WriteHeader(http.StatusOK)

}

// verify is a http handler. It takes the token from the request params and runs it through the verification flow. If the token checks out, it writes a session cookie to the request, and then returns 200 with a body matching that of /auth/me
//
// GET
func verify(w http.ResponseWriter, r *http.Request) {
	// if r.Method != "GET" {
	// 	http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
	// 	return
	// }
	params := r.URL.Query()
	token := params.Get("token")
	if token == "" {
		http.Error(w, "Missing token parameter", http.StatusBadRequest)
		return
	}
	client, err := dbclient.New(DatabaseURL)
	if err != nil {
		console.Error(err.Error())
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer client.Close()
	cookie, patron, err := auth.IssueToken(token, *client)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) {
			http.Error(w, "Invalid token", http.StatusBadRequest)
			return
		}
		if errors.Is(err, dbclient.ErrPatronDoesNotExist) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		console.Error(err.Error())
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Now().Add(auth.SessionExpTime),
		Name:     SessionCookieName,
		Value:    cookie,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Domain:   SessionCookieDomain,
	})
	if err := json.NewEncoder(w).Encode(patron); err != nil {
		// should never fail, just in case.
		http.Error(w, "Failed to generate JSON response", http.StatusInternalServerError)
		return
	}

	// write cookie after json works
	http.SetCookie(w, &http.Cookie{
		Expires:  time.Now().Add(auth.SessionExpTime),
		Name:     SessionCookieName,
		Value:    cookie,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Domain:   SessionCookieDomain,
	})

}

func logOut(w http.ResponseWriter, _ *http.Request) {
	cookie := &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   SessionCookieDomain,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
}

func authMiddleware(token string, client dbclient.DbClient) *auth.Patron {
	claims, err := auth.ValidateToken(token, client)
	if err != nil {
		// log the error; return nil
		console.Error(err.Error())
		return nil // consumers should reject any nil result as 403 Unauthorized
	}
	return &claims.Patron
}

func parseCookie(r *http.Request, target *string) error {

	cookie, err := r.Cookie(SessionCookieName)
	if err == nil {
		*target = cookie.Value
		return nil
	}
	return err
}

func main() {
	// ==== Routers ====
	r := chi.NewRouter()
	authRouter := chi.NewRouter()

	// ==== Middleware ====
	r.Use(middleware.StripSlashes)

	// ==== SPA handler ====
	handler, err := spa.Handler(content, "frontend/dist", "index.html", true)
	if err != nil {
		log.Fatalf("failed to initialize SPA handler: %v", err)
	}
	// example route
	r.Get("/test", helloWorld)

	// ==== Auth ====
	authRouter.Get("/me", me)
	authRouter.Post("/logout", logOut)
	// ==== Magic Link ====
	authRouter.Get("/magic-link/verify", verify)
	authRouter.Post("/magic-link/request", requestToken)

	r.Handle("/", handler)
	r.Mount("/auth", authRouter)

	log.Println("Starting server on :8080")
	http.ListenAndServe(":8080", r)
}
