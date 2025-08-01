
create table organisation(
    id serial primary key,
    name varchar
);

create table fleet(
    id serial primary key,
    name varchar,
    organisation bigint references organisation(id)
);

create table veichle(
    vin int primary key,
    manufacturer varchar,
    model varchar,
    fleet_id bigint references fleet,
    owner varchar,
    registrationStatus varchar,
    fuel_level bigint,
    is_active bool,
    last_update TIMESTAMP
);

create table telemetry(
    id serial primary key,
    gps varchar,
    speed bigint,
    engine_status varchar,
    fuel_level bigint,
    odometer bigint,
    code bigint,
    time_stamp TIMESTAMP,
    vin int references veichle
);

insert into fleet (name,organisation) values('fleet3',1);

INSERT INTO veichle (vin,manufacturer,model,fleet_id,owner,registrationStatus,fuel_level,is_active,last_update)
values (1233,'mahindra','xuv',1,'aayush','Active','50',true,'2025-08-1 19:10:25-07');

INSERT INTO telemetry (gps,speed,engine_status,fuel_level,odometer,code,time_stamp,vin)
	values ('some cord',40,'good',18,1002,200,'2025-08-1 18:11:25-07',1231);