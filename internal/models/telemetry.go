package models

import (
	"fmt"

	log "github.com/sirupsen/logrus"
)

func AddTelemetry(teleNow TelemetryReq) error {
	query := `
	INSERT INTO telemetry (gps,speed,engine_status,fuel_level,odometer,code,time_stamp,vin)
	values ($1,$2,$3,$4,$5,$6,$7,$8)
	`

	query_v := `
	INSERT INTO veichle (fuel_level,last_update)
	values ($1,$2)
	`

	connection := GetClient()
	var id int
	err := connection.QueryRow(ctx, query, teleNow.GPS, teleNow.Speed, teleNow.EngineStatus, teleNow.FuelLevel, teleNow.Odometer, teleNow.Code, teleNow.Timestamp, teleNow.VIN).Scan(&id)
	if err != nil {
		log.Warn(err)
		return fmt.Errorf("error creating resourse")
	}

	err_v := connection.QueryRow(ctx,query_v,teleNow.FuelLevel,teleNow.Timestamp).Scan(&id)
	if err_v != nil{
		log.Warn(err_v)
		return fmt.Errorf("error creating resourse")
	}

	return nil
}

func GetDistance(fleetId int) (int,error) {
	var total_dist = 0
	queryVechInFleet := `
		SELECT vin FROM veichle
		WHERE fleet_id = $1 
	`

	connection := GetClient()
	rows,err:= connection.Query(ctx,queryVechInFleet,fleetId)
	if err != nil{
		log.Warn(err)
		return -1,fmt.Errorf("error fetching vin")
	}

	for rows.Next(){
		var vin int
		err := rows.Scan(&vin)
		if err != nil{
			log.Warn("error getting the rows vin",err)
			return -1, fmt.Errorf("err getting the rows vin")
		}
		
		telemetry_query_1 := `
			SELECT odometer from telemetry
			Where DATE(`+"`time_stamp`"+`) = CURDATE()
			ORDER BY date DESC
			LIMIT 1
		`

		telemetry_query_2 := `
			SELECT odometer from telemetry
			Where DATE(`+"`time_stamp`"+`) = CURDATE()
			ORDER BY date ASC
			LIMIT 1
		`

		var odometerCur int
		err = connection.QueryRow(ctx,telemetry_query_1).Scan(&odometerCur)
		if err != nil {
			log.Warn(err)
			return -1, fmt.Errorf("error getting odometer data")
		}
		var odometerBegining int
		err = connection.QueryRow(ctx,telemetry_query_2).Scan(&odometerBegining)
		if err != nil {
			log.Warn(err)
			return -1, fmt.Errorf("error getting odometer data")
		}
		
		total_dist += odometerCur-odometerBegining
	}
	return total_dist,nil
}