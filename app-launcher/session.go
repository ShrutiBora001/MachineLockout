package main

type Session struct {
	Username string
	Role     string // "admin" or "user"
	Token    string // JWT
}

