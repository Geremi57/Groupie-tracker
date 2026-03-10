package models

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	LocationsURL string   `json:"locations"`
	DatesURL     string   `json:"concertDates"`
	RelationsURL string   `json:"relations"`
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type Locations struct {
	ID             int                 `json:"id"`
	Locations []string `json:"locations"`
}

type Dates struct {
	ID             int                 `json:"id"`
	Dates []string `json:"dates"`
}

type FullArtist struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Image string `json:"image"`
	Members []string `json:"members"`
	CreationDate int `json:"creationDate"`
	FirstAlbum string `json:"firstAlbum"`

	Locations []string `json:"locations"`
	Dates []string `json:"dates"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type IndexRelation struct {
	Index []Relation `json:"index"`
}
