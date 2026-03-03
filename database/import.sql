COPY consumptions(meter_id, reading_date, active, reactive_inductive, reactive_capacitive, exported)
FROM 'database/consumptions.csv'
DELIMITER ','
CSV HEADER;
