package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hexops/autogold/v2"
)

func TestUserProfileEndpoint_AutogoldInline(t *testing.T) {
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

	// The golden master is now directly in your code!
	// Just use Expect(nil) and autogold will fill it in automatically.
	autogold.Expect(UserProfile{
		ID: 2305, Username: "pbernard", Email: "sophie.dubois@exemple.fr",
		FullName:    "Jean Durand",
		PhoneNumber: "+33 4 78 00 00 04",
		DateOfBirth: "1345-10-05",
		CreatedAt: time.Date(2020,
			9,
			4,
			1,
			47,
			15,
			0,
			time.UTC),
		UpdatedAt: time.Date(2024,
			5,
			13,
			21,
			32,
			41,
			0,
			time.UTC),
		IsActive:         true,
		SubscriptionTier: "Premium",
		AccountBalance:   29.34,
		LoginCount:       444,
		LastLoginIP:      "203.0.113.1",
		ProfileImageURL:  "https://exemple.fr/avatars/2.jpg",
		Address: Address{
			Street:     "45 Quai Saint-Antoine",
			City:       "Vénissieux",
			State:      "Rhône",
			ZipCode:    "69004",
			Country:    "France",
			Latitude:   45.72346905605014,
			Longitude:  4.894342435746909,
			IsVerified: true,
			Type:       "Travail",
		},
	}).Equal(t, profile)
}
