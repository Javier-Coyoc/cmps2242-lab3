/*
Task 2: Implement Required Routes (20 points)
In web-api/cmd/api/main.go, create handlers for the following four required routes:
GET / - Home route that returns "Welcome to the Shapes API"
GET /health - Health check route that returns "Server is running"
GET /about - About route that returns your name only
GET /time - Time route that returns the current server time (use time.Now())
Each handler must:
• Accept (w http.ResponseWriter, r *http.Request) parameters
• Write a response using w.Write([]byte(...))
• Return plain text (not JSON or HTML)
*/
package main

import (
	"net/http"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

func about(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Javier Coyoc"))
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	currTime := time.Now()
	w.Write([]byte(currTime.String()))
}

func quote(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("We suffer more in imagination than in reality"))
}
