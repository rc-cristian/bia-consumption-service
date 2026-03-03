CREATE TABLE IF NOT EXISTS consumptions (
    id SERIAL PRIMARY KEY,
    meter_id INT NOT NULL,
    reading_date DATE NOT NULL,
    active NUMERIC,
    reactive_inductive NUMERIC,
    reactive_capacitive NUMERIC,
    exported NUMERIC
);

