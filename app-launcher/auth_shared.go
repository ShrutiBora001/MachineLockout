package main

// In a real system this would be managed securely and not embedded.
// For now (mock logins) a local service signs and the launcher verifies.
var jwtSigningKey = []byte("machine-launcher-dev-secret-change-me")

const (
	authBaseURL = "http://127.0.0.1:8787"
)

