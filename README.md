1. Descripción

Este documento detalla la configuración de la base de datos PostgreSQL para el microservicio BIA Consumption Service, así como los pasos para importar los datos de consumos eléctricos de ejemplo.

2. Requisitos

PostgreSQL 12+

Acceso a la terminal psql o cliente GUI (pgAdmin, DBeaver, etc.)

Archivos de datos: schema.sql y consumptions.csv


3. Creación de la base de datos

Abrir la terminal de PostgreSQL:

psql -U postgres

Crear la base de datos bia_db:


CREATE DATABASE bia_db;


Conectarse a la base de datos:

\c bia_db

4. Crear la tabla de consumos

Ejecutar el script schema.sql que contiene la estructura de la tabla consumptions:

-- schema.sql

CREATE TABLE consumptions (
    id SERIAL PRIMARY KEY,
    meter_id INT NOT NULL,
    reading_date TIMESTAMP NOT NULL,
    active NUMERIC DEFAULT 0,
    reactive_inductive NUMERIC DEFAULT 0,
    reactive_capacitive NUMERIC DEFAULT 0,
    exported NUMERIC DEFAULT 0
);

5. Importación de datos desde CSV

Colocar consumptions.csv en la carpeta database/ del proyecto.

Ejecutar el siguiente comando para importar los datos:

COPY consumptions(meter_id, reading_date, active, reactive_inductive, reactive_capacitive, exported)
FROM '/ruta/a/database/consumptions.csv'
DELIMITER ','
CSV HEADER;

Notas:

Reemplazar /ruta/a/database/consumptions.csv con la ruta absoluta de tu archivo CSV.

CSV HEADER indica que la primera fila del CSV contiene los nombres de las columnas.


6. Verificación de datos

Para comprobar que los datos fueron importados correctamente:


SELECT * FROM consumptions LIMIT 10;


Deberías obtener filas con información de los consumos por medidor y fecha.


7. Buenas prácticas


Mantener schema.sql y consumptions.csv versionados junto con el proyecto.

No subir archivos .env con credenciales de base de datos al repositorio público.

Validar que los tipos de datos y valores predeterminados coincidan con los requerimientos del microservicio.
