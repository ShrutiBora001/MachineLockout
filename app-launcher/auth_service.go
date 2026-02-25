package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func startAuthService() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})
	mux.HandleFunc("/login", handleLogin)

	srv := &http.Server{
		Addr:              "127.0.0.1:8787",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		// If already running, that’s fine (centralized service).
		if strings.Contains(strings.ToLower(err.Error()), "address already in use") {
			return nil
		}
		return err
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	return nil
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	if username == "" {
		http.Error(w, "missing username", http.StatusBadRequest)
		return
	}

	role, err := mockRoleForUsername(username, req.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	tokenStr, err := issueJWT(username, role)
	if err != nil {
		http.Error(w, "failed to issue token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(loginResponse{Token: tokenStr})
}

func mockRoleForUsername(username, password string) (string, error) {
	switch username {
	case "admin":
		if password != "TandonMakes" {
			return "", errors.New("bad password")
		}
		return "admin", nil
	case "usera", "userb":
		return "user", nil
	default:
		return "", errors.New("unknown user")
	}
}

func issueJWT(username, role string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  username,
		"role": role,
		"iss":  "machine-launcher-auth",
		"iat":  now.Unix(),
		"exp":  now.Add(12 * time.Hour).Unix(),
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(jwtSigningKey)
}

