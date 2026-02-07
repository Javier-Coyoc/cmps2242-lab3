package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFactorial(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Home Handler",
			handler:        home,
			expectedStatus: http.StatusOK,
			expectedBody:   "Welcome to the Shapes API",
		},
		{
			name:           "Health Handler",
			handler:        health,
			expectedStatus: http.StatusOK,
			expectedBody:   "Server is running",
		},
		{
			name:           "About Handler",
			handler:        about,
			expectedStatus: http.StatusOK,
			expectedBody:   "Javier Coyoc",
		},
		{
			name:           "Time Handler",
			handler:        timeHandler,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Quote Handler",
			handler:        quote,
			expectedStatus: http.StatusOK,
			expectedBody:   "We suffer more in imagination than in reality",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			rr := httptest.NewRecorder()
			tt.handler.ServeHTTP(rr, req)
			if rr.Code != tt.expectedStatus {
				t.Errorf("got %v, expected %v", rr.Code, tt.expectedStatus)
			}
			if tt.name == "Time Handler" {
				if rr.Body.String() == "" {
					t.Errorf("Time handler returned empty body")
				}
				return
			}

			if rr.Body.String() != tt.expectedBody {
				t.Errorf("got %v, expected %v", rr.Body.String(), tt.expectedBody)
			}
		})
	}
}
