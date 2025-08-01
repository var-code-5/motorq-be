package models

import (
	"fmt"
	log "github.com/sirupsen/logrus"

	"github.com/jackc/pgx/v5"
)

func AddVeichle(newVeichle Veichle) error{
	connection := GetClient()

	id_exists_sql := `
		SELECT * FROM veichle
		WHERE vin = $1
	`
	var id int

	err := connection.QueryRow(ctx,id_exists_sql).Scan(&id)
	if err == pgx.ErrNoRows{
		create_sql := `
			INSERT INTO veichle (vin,manufacturer,model,fleet_id,owner,registrationStatus,fuel_level,is_active,last_update)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		`

		var id int
		err := connection.QueryRow(ctx,create_sql,newVeichle.VIN,newVeichle.Manufacturer,newVeichle.Model,newVeichle.FleetID,newVeichle.Owner,newVeichle.RegistrationStatus,newVeichle.FuelLevel,newVeichle.IsActive,newVeichle.LastUpdate).Scan(&id)
		if err != nil{
			log.Warn(err)
			return fmt.Errorf("error creating resourse")
		}
		return nil
	}

	return fmt.Errorf("veichle of same id exists")
}

func GetActiveVeichles(fleet_id int)(int,int,error){
	connection := GetClient()

	if connection == nil{
		log.Info("empty connection string")
	}

	active_q :=`
		SELECT is_active FROM veichle
		WHERE fleet_id = $1
	`

	rows,err:= connection.Query(ctx,active_q,fleet_id)
	if err!=nil {
		log.Warn(err)
		return -1,-1,fmt.Errorf("error fetching the data of veichle")
	}

	var active int = 0
	var inactive int = 0

	for rows.Next(){
		var is_active bool
		err := rows.Scan(&is_active)
		if err!= nil {
			log.Warn(err)
			return -1,-1,fmt.Errorf("error getting the active count")
		}
		if is_active{
			active += 1
		}else {
			inactive += 1
		}
	}

	return active,inactive,nil
}

func GetFuelLevel(fleet_id int)(int,error){
	connection := GetClient()

	active_q :=`
		SELECT fuel_level FROM veichle
		WHERE fleet_id = $1
	`

	rows,err:= connection.Query(ctx,active_q,fleet_id)
	if err!=nil {
		log.Warn(err)
		return -1,fmt.Errorf("error fetching the data of veichle")
	}

	total_fuel := 0
	total_veichles := 0
	for rows.Next(){
		var fuel_level int
		err := rows.Scan(&fuel_level)
		if err != nil{
			return  -1,fmt.Errorf("error getting the rows")
		}
		total_fuel += fuel_level
		total_veichles += 1
	}

	return total_fuel/total_veichles,nil
}