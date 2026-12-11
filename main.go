package main

import (
 "encoding/json"
 "fmt"
 "html/template"
 "net/http"
)

// 1.describing data structure that comes from the API
type Artist struct {
 ID           int                 `json:"id"`
 Image        string              `json:"image"`
 Name         string              `json:"name"`
 Members      []string            `json:"members"`
 CreationDate int                 `json:"creationDate"`
 FirstAlbum   string              `json:"firstAlbum"`
 DatesLocations map[string][]string // here we will add concerts from the 2nd endpoint
}
// Structure endpoint for the relation of the cities and dateslation
type RelationResponse struct {
 Index []struct {
  ID             int                 `json:"id"`
  DatesLocations map[string][]string `json:"datesLocations"`
 } `json:"index"`
}
var artists []Artist // variable where all the downloaded groups are stored
func main() {
 // downloading data from the api once when we start the rogram
 err := loadData()
 if err != nil {
  fmt.Println("Downloading data with the API ERRRROOORRRR:", err)
  return
 }
 fmt.Println("Data is downloaded successfully! The overall number of the concerts:", len(artists))

 // main page adress
 http.HandleFunc("/", homeHandler)

 fmt.Println("Server is at port: http://localhost:8080")
 err = http.ListenAndServe(":8080", nil)
 if err != nil {
  fmt.Println("Server error", err)
 }
}

// the func below downloads info and then unites it
func loadData() error {
 // downloading the list of the groups
 resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
 if err != nil {
  return err
 }
 defer resp.Body.Close()

 err = json.NewDecoder(resp.Body).Decode(&artists)
 if err != nil {
  return err
 }

 // doenloading dates and concert cities
 relResp, err := http.Get("https://groupietrackers.herokuapp.com/api/relation")
 if err != nil {
  return err
 }
 defer relResp.Body.Close()

 var relations RelationResponse
 err = json.NewDecoder(relResp.Body).Decode(&relations)
 if err != nil {
  return err
 }

 // addind concerts to each group one by one
 for i := range artists {
  if i < len(relations.Index) {
   artists[i].DatesLocations = relations.Index[i].DatesLocations
  }
 }

 return nil
}

// main page errors
func homeHandler(w http.ResponseWriter, r *http.Request) {
 // handling wrong adress
 if r.URL.Path != "/" {
  http.Error(w, "404 - Page not found", http.StatusNotFound)
  return
 }

 // allowing only get requests
 if r.Method != http.MethodGet {
  http.Error(w, "405 - Method not allowed", http.StatusMethodNotAllowed)
  return
 }

 // downloading html template and giving it the list of the artists
 tmpl, err := template.ParseFiles("index.html")
 if err != nil {
  http.Error(w, "500 - Template execution error", http.StatusInternalServerError)
  return
 }

 tmpl.Execute(w, artists)
}