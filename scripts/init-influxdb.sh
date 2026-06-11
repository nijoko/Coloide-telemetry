#!/bin/bash
set -e

echo "Esperando a que InfluxDB esté disponible en ${INFLUX_HOST}:${INFLUX_PORT}..."
until curl -s -f "http://${INFLUX_HOST}:${INFLUX_PORT}/health" > /dev/null; do
  sleep 2
done
echo "InfluxDB listo."

# Crear token de escritura (telegraf)
echo "Creando token de escritura..."
influx auth create --host "http://${INFLUX_HOST}:${INFLUX_PORT}" \
  --org ${INFLUX_ORG} --token ${INFLUX_TOKEN} \
  --write-bucket ${INFLUX_BUCKET} --description "telegraf_writer" \
  2>/dev/null || echo "Token telegraf_writer ya existe."

# Crear token de lectura (grafana)
echo "Creando token de lectura..."
influx auth create --host "http://${INFLUX_HOST}:${INFLUX_PORT}" \
  --org ${INFLUX_ORG} --token ${INFLUX_TOKEN} \
  --read-bucket ${INFLUX_BUCKET} --description "grafana_reader" \
  2>/dev/null || echo "Token grafana_reader ya existe."

echo "Inicialización completada."