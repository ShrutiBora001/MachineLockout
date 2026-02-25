package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func loginAndVerify(ctx context.Context, username, password string) (Session, error) {
	token, err := authLogin(ctx, username, password)
	if err != nil {
		return Session{}, err
	}

	sess, err := verifyJWT(token)
	if err != nil {
		return Session{}, err
	}
	sess.Token = token
	return sess, nil
}

func authLogin(ctx context.Context, username, password string) (string, error) {
	body, _ := json.Marshal(loginRequest{Username: username, Password: password})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, authBaseURL+"/login", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("invalid login")
	}

	var out loginResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", errors.New("empty token")
	}
	return out.Token, nil
}

func verifyJWT(tokenString string) (Session, error) {
	parsed, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSigningKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return Session{}, err
	}
	if !parsed.Valid {
		return Session{}, errors.New("invalid token")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Session{}, errors.New("invalid claims")
	}

	sub, _ := claims["sub"].(string)
	role, _ := claims["role"].(string)
	if sub == "" || role == "" {
		return Session{}, errors.New("missing claims")
	}

	return Session{
		Username: sub,
		Role:     role,
	}, nil
}

