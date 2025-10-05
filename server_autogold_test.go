package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hexops/autogold/v2"
)

func TestUserProfileEndpoint_Autogold(t *testing.T) {
	// Set the seed to ensure deterministic results
	seed = 42

	// Create a request to the endpoint
	req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	w := httptest.NewRecorder()

	// Call the handler
	handleUserProfile(w, req)

	// Check status code
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	// Parse the response
	var profile UserProfile
	if err := json.NewDecoder(w.Body).Decode(&profile); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// That's it! Autogold handles the assertion for us.
	// No need to write out all the expected fields manually!
	autogold.ExpectFile(t, profile)
}
