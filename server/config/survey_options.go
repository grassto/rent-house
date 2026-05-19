package config

import (
	_ "embed"
	"encoding/json"
	"log"
)

//go:embed survey_options.json
var surveyOptionsJSON []byte

type SurveyOptions struct {
	Locations        []string      `json:"locations"`
	BudgetRanges     []BudgetRange `json:"budget_ranges"`
	RentTypes        []string      `json:"rent_types"`
	RoomTypes        []string      `json:"room_types"`
	FurnishTypes     []string      `json:"furnish_types"`
	ExtraTags        []string      `json:"extra_tags"`
	SubwayDistances  []string      `json:"subway_distances"`
	MoveInOptions    []string      `json:"move_in_options"`
	ParkingOptions   []string      `json:"parking_options"`
}

type BudgetRange struct {
	Label string `json:"label"`
	Min   int    `json:"min"`
	Max   int    `json:"max"`
}

func LoadSurveyOptions() *SurveyOptions {
	var opts SurveyOptions
	if err := json.Unmarshal(surveyOptionsJSON, &opts); err != nil {
		log.Fatalf("failed to load survey options: %v", err)
	}
	return &opts
}
