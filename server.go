package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

var seed int64

type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	ZipCode    string `json:"zip_code"`
	Country    string `json:"country"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	IsVerified bool `json:"is_verified"`
	IsPrimary  bool `json:"is_primary"`
	Type       string `json:"type"`
}

type UserProfile struct {
	ID              int       `json:"id"`
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	FullName        string    `json:"full_name"`
	PhoneNumber     string    `json:"phone_number"`
	DateOfBirth     string    `json:"date_of_birth"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	IsActive        bool      `json:"is_active"`
	IsVerified      bool      `json:"is_verified"`
	SubscriptionTier string   `json:"subscription_tier"`
	AccountBalance  float64   `json:"account_balance"`
	LoginCount      int       `json:"login_count"`
	LastLoginIP     string    `json:"last_login_ip"`
	ProfileImageURL string    `json:"profile_image_url"`
	Address         Address   `json:"address"`
}

var (
	streets = []string{"12 Rue de la République", "45 Quai Saint-Antoine", "78 Avenue Jean Jaurès", "23 Rue du Président Édouard Herriot", "56 Cours Lafayette"}
	cities = []string{"Lyon", "Villeurbanne", "Vénissieux", "Caluire-et-Cuire", "Bron"}
	states = []string{"Auvergne-Rhône-Alpes", "Rhône", "Métropole de Lyon"}
	zipcodes = []string{"69001", "69002", "69003", "69004", "69005", "69006", "69007", "69008"}
	countries = []string{"France"}
	addressTypes = []string{"Domicile", "Travail", "Facturation", "Livraison"}

	usernames = []string{"jdurand", "mmartin", "pbernard", "sdubois", "lthomas"}
	emails = []string{"jean.durand@exemple.fr", "marie.martin@exemple.fr", "pierre.bernard@exemple.fr", "sophie.dubois@exemple.fr", "luc.thomas@exemple.fr"}
	fullNames = []string{"Jean Durand", "Marie Martin", "Pierre Bernard", "Sophie Dubois", "Luc Thomas"}
	phones = []string{"+33 4 78 00 00 01", "+33 4 78 00 00 02", "+33 4 78 00 00 03", "+33 4 78 00 00 04", "+33 4 78 00 00 05"}
	tiers = []string{"Gratuit", "Basique", "Premium", "Entreprise"}
	ips = []string{"192.168.1.1", "10.0.0.1", "172.16.0.1", "203.0.113.1"}
	imageURLs = []string{
		"https://exemple.fr/avatars/1.jpg",
		"https://exemple.fr/avatars/2.jpg",
		"https://exemple.fr/avatars/3.jpg",
	}
)

func generateUserProfile(r *rand.Rand) UserProfile {
	return UserProfile{
		ID:              r.Intn(10000),
		Username:        usernames[r.Intn(len(usernames))],
		Email:           emails[r.Intn(len(emails))],
		FullName:        fullNames[r.Intn(len(fullNames))],
		PhoneNumber:     phones[r.Intn(len(phones))],
		DateOfBirth:     fmt.Sprintf("1%03d-%02d-%02d", r.Intn(1000), r.Intn(12)+1, r.Intn(28)+1),
		CreatedAt:       time.Date(2020, time.Month(r.Intn(12)+1), r.Intn(28)+1, r.Intn(24), r.Intn(60), r.Intn(60), 0, time.UTC),
		UpdatedAt:       time.Date(2024, time.Month(r.Intn(12)+1), r.Intn(28)+1, r.Intn(24), r.Intn(60), r.Intn(60), 0, time.UTC),
		IsActive:        r.Intn(2) == 1,
		IsVerified:      r.Intn(2) == 1,
		SubscriptionTier: tiers[r.Intn(len(tiers))],
		AccountBalance:  float64(r.Intn(100000)) / 100.0,
		LoginCount:      r.Intn(1000),
		LastLoginIP:     ips[r.Intn(len(ips))],
		ProfileImageURL: imageURLs[r.Intn(len(imageURLs))],
		Address: Address{
			Street:     streets[r.Intn(len(streets))],
			City:       cities[r.Intn(len(cities))],
			State:      states[r.Intn(len(states))],
			ZipCode:    zipcodes[r.Intn(len(zipcodes))],
			Country:    countries[r.Intn(len(countries))],
			Latitude:   45.75 + (r.Float64() * 0.2) - 0.1,  // Around Lyon's latitude
			Longitude:  4.85 + (r.Float64() * 0.2) - 0.1,   // Around Lyon's longitude
			IsVerified: r.Intn(2) == 1,
			IsPrimary:  r.Intn(2) == 1,
			Type:       addressTypes[r.Intn(len(addressTypes))],
		},
	}
}

func handleUserProfile(w http.ResponseWriter, r *http.Request) {
	rng := rand.New(rand.NewSource(seed))
	profile := generateUserProfile(rng)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func main() {
	flag.Int64Var(&seed, "seed", 42, "Random seed for generating user profiles")
	port := flag.Int("port", 8080, "Port to listen on")
	flag.Parse()

	http.HandleFunc("/user/profile", handleUserProfile)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Server starting on http://localhost%s with seed %d", addr, seed)
	log.Printf("Try: curl http://localhost%s/user/profile", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

