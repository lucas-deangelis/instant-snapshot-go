package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUserProfileEndpoint_Manual(t *testing.T) {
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

	// Now the painful part: manually asserting every single field!
	if profile.ID != 2305 {
		t.Errorf("Expected ID to be 2305, got %d", profile.ID)
	}
	if profile.Username != "pbernard" {
		t.Errorf("Expected Username to be 'pbernard', got %s", profile.Username)
	}
	if profile.Email != "sophie.dubois@exemple.fr" {
		t.Errorf("Expected Email to be 'sophie.dubois@exemple.fr', got %s", profile.Email)
	}
	if profile.FullName != "Jean Durand" {
		t.Errorf("Expected FullName to be 'Jean Durand', got %s", profile.FullName)
	}
	if profile.PhoneNumber != "+33 4 78 00 00 04" {
		t.Errorf("Expected PhoneNumber to be '+33 4 78 00 00 04', got %s", profile.PhoneNumber)
	}
	if profile.DateOfBirth != "1345-10-05" {
		t.Errorf("Expected DateOfBirth to be '1345-10-05', got %s", profile.DateOfBirth)
	}
	expectedCreatedAt := time.Date(2020, 9, 4, 1, 47, 15, 0, time.UTC)
	if !profile.CreatedAt.Equal(expectedCreatedAt) {
		t.Errorf("Expected CreatedAt to be %v, got %v", expectedCreatedAt, profile.CreatedAt)
	}
	expectedUpdatedAt := time.Date(2024, 5, 13, 21, 32, 41, 0, time.UTC)
	if !profile.UpdatedAt.Equal(expectedUpdatedAt) {
		t.Errorf("Expected UpdatedAt to be %v, got %v", expectedUpdatedAt, profile.UpdatedAt)
	}
	if profile.IsActive != true {
		t.Errorf("Expected IsActive to be true, got %v", profile.IsActive)
	}
	if profile.IsVerified != false {
		t.Errorf("Expected IsVerified to be false, got %v", profile.IsVerified)
	}
	if profile.SubscriptionTier != "Premium" {
		t.Errorf("Expected SubscriptionTier to be 'Premium', got %s", profile.SubscriptionTier)
	}
	if profile.AccountBalance != 29.34 {
		t.Errorf("Expected AccountBalance to be 29.34, got %.2f", profile.AccountBalance)
	}
	if profile.LoginCount != 444 {
		t.Errorf("Expected LoginCount to be 444, got %d", profile.LoginCount)
	}
	if profile.LastLoginIP != "203.0.113.1" {
		t.Errorf("Expected LastLoginIP to be '203.0.113.1', got %s", profile.LastLoginIP)
	}
	if profile.ProfileImageURL != "https://exemple.fr/avatars/2.jpg" {
		t.Errorf("Expected ProfileImageURL to be 'https://exemple.fr/avatars/2.jpg', got %s", profile.ProfileImageURL)
	}

	// And now the nested Address object... even more painful!
	if profile.Address.Street != "45 Quai Saint-Antoine" {
		t.Errorf("Expected Address.Street to be '45 Quai Saint-Antoine', got %s", profile.Address.Street)
	}
	if profile.Address.City != "Vénissieux" {
		t.Errorf("Expected Address.City to be 'Vénissieux', got %s", profile.Address.City)
	}
	if profile.Address.State != "Rhône" {
		t.Errorf("Expected Address.State to be 'Rhône', got %s", profile.Address.State)
	}
	if profile.Address.ZipCode != "69004" {
		t.Errorf("Expected Address.ZipCode to be '69004', got %s", profile.Address.ZipCode)
	}
	if profile.Address.Country != "France" {
		t.Errorf("Expected Address.Country to be 'France', got %s", profile.Address.Country)
	}
	// Float precision can vary, so we check with a small delta
	if profile.Address.Latitude < 45.723 || profile.Address.Latitude > 45.724 {
		t.Errorf("Expected Address.Latitude to be around 45.723469, got %f", profile.Address.Latitude)
	}
	if profile.Address.Longitude < 4.894 || profile.Address.Longitude > 4.895 {
		t.Errorf("Expected Address.Longitude to be around 4.894342, got %f", profile.Address.Longitude)
	}
	if profile.Address.IsVerified != true {
		t.Errorf("Expected Address.IsVerified to be true, got %v", profile.Address.IsVerified)
	}
	if profile.Address.IsPrimary != false {
		t.Errorf("Expected Address.IsPrimary to be false, got %v", profile.Address.IsPrimary)
	}
	if profile.Address.Type != "Travail" {
		t.Errorf("Expected Address.Type to be 'Travail', got %s", profile.Address.Type)
	}

	// Whew! That was exhausting. And if anything changes, we have to update all of this!
}
