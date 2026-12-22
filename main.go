
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"
    "strings"
)

// Artist information from the API
type Artist struct {
	ID             int                 `json:"id"`
	Image          string              `json:"image"`
	Name           string              `json:"name"`
	Members        []string            `json:"members"`
	CreationDate   int                 `json:"creationDate"`
	FirstAlbum     string              `json:"firstAlbum"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// Relation information
type RelationResponse struct {
	Index []struct {
		ID             int                 `json:"id"`
		DatesLocations map[string][]string `json:"datesLocations"`
	} `json:"index"`
}

var artists []Artist

var client = &http.Client{
	Timeout: 10 * time.Second,
}

func main() {

	// Download API data
	err := loadData()
	if err != nil {
		fmt.Println("Error downloading data:", err)
		return
	}

	fmt.Println("Data downloaded successfully!")
	fmt.Println("Number of artists:", len(artists))

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist", artistHandler)

	// Start server
	fmt.Println("Server is running at http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}

// Download and combine API information
func loadData() error {

	// Download artists
	resp, err := client.Get("https://groupietrackers.01edu.ai/api/artists")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("artists API returned status: %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(&artists)
	if err != nil {
		return err
	}

	// Download relations
	relResp, err := client.Get("https://groupietrackers.01edu.ai/api/relation")
	if err != nil {
		return err
	}
	defer relResp.Body.Close()

	if relResp.StatusCode != http.StatusOK {
		return fmt.Errorf("relation API returned status: %d", relResp.StatusCode)
	}

	var relations RelationResponse

	err = json.NewDecoder(relResp.Body).Decode(&relations)
	if err != nil {
		return err
	}

	// Match relations with artists using IDs
	relationMap := make(map[int]map[string][]string)

	for _, relation := range relations.Index {
		relationMap[relation.ID] = relation.DatesLocations
	}

	for i := range artists {
		artists[i].DatesLocations = relationMap[artists[i].ID]
	}

	return nil
}

// Main page - artist gallery
func homeHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Template loading error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, artists)
	if err != nil {
		fmt.Println("Template execution error:", err)
	}
}

func formatLocation(location string) string {
    location = strings.ReplaceAll(location, "_", " ")
    location = strings.ReplaceAll(location, "-", ", ")

    return strings.Title(location)
}

// Individual artist page
func artistHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get artist ID from URL
	idString := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

	// Find artist
	var selectedArtist *Artist

	for i := range artists {
		if artists[i].ID == id {
			selectedArtist = &artists[i]
			break
		}
	}

	// Artist not found
	if selectedArtist == nil {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}

	// Load artist template
	funcMap := template.FuncMap{
    "replaceLocation": formatLocation,
}

tmpl, err := template.New("artist.html").Funcs(funcMap).ParseFiles("artist.html")
	if err != nil {
		http.Error(w, "Template loading error", http.StatusInternalServerError)
		return
	}

	// Display artist information
	err = tmpl.Execute(w, selectedArtist)
	if err != nil {
		fmt.Println("Template execution error:", err)
	}
}
