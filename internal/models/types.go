package models

import "github.com/augurysys/timestamp"

type Veichle struct{
	VIN int `json:"vin"`
	Manufacturer string `json:"manufacturer"`
	Model string `json:model`
	FleetID int `json:fleet_id`
	Owner string `json:"owner"`
	RegistrationStatus string `json:"registrationStatus"`
	FuelLevel int `json:"fuel_level" omitempty`
	IsActive bool `json:"is_active"`
	LastUpdate int `json:"last_update"`
}

type TelemetryReq struct{
	GPS	string `json:"gps"`
	Speed int `json:"speed"`
	EngineStatus string `json:"engine_status"`
	FuelLevel int `json"fuel_level"`
	Odometer int `json:"odometer"`
	Code int `json:"code"`
	Timestamp timestamp.Timestamp `json:"time_stamp"`
	VIN int `json:"vin"`
}
