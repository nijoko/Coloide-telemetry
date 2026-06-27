#!/usr/bin/env python3
"""
Simulador de datos para el proyecto Coloide - PolyNatural.
Genera variables de proceso para múltiples equipos (PolySani o Poly Fungi),
con rangos realistas y evolución gradual (random walk).
Los equipos se almacenan en una lista plana, cada uno con sus metadatos.
Publica por MQTT los datos (incluye system_time para paneles).
"""

import json
import os
import random
import time
from datetime import datetime, timezone
from zoneinfo import ZoneInfo                     # <--- AÑADIDO
from typing import Dict, Any, List, Optional

try:
    import paho.mqtt.client as mqtt
except ImportError as exc:
    raise SystemExit(
        "Falta dependencia paho-mqtt. Instala con: pip install -r requirements.txt"
    ) from exc

# ---------------------------- Configuración ----------------------------
INTERVALO_SEGUNDOS = 5

MQTT_HOST = os.getenv("MQTT_HOST", "localhost")
MQTT_PORT = int(os.getenv("MQTT_PORT", "1883"))
MQTT_KEEPALIVE = int(os.getenv("MQTT_KEEPALIVE", "60"))
MQTT_USERNAME = os.getenv("MQTT_USERNAME", "coloide")
MQTT_PASSWORD = os.getenv("MQTT_PASSWORD", "coloide123456")
MQTT_TOPIC_PREFIX = os.getenv("MQTT_TOPIC_PREFIX", "coloid")

# Rangos y límites de las variables (min, max, incremento típico)
RANGOS = {
    "ph": (6.5, 8.0, 0.05),
    "orp": (500, 800, 10),
    "temperature": (15.0, 35.0, 0.3),
    "free_chlorine": (0.5, 2.0, 0.1),
    "fungicide_volume": (0, 500, 5),
    "fruit_quantity": (0, 50000, 200),
    "line_temperature": (15.0, 35.0, 0.2),
    "fungicide_concentration": (0.01, 0.15, 0.005),
    "tank_water_volume": (100, 1000, 10),
    "ppm": (75.0, 100.0, 0.5)
}

# ---------------------------- Clase Equipo (plana) ----------------------------
class Equipo:
    """Representa un equipo con todos sus metadatos y estado actual."""
    def __init__(self, equipo_id: str, tipo: str, empresa: str, planta: str, linea: str,
                 config_inicial: Optional[Dict] = None):
        self.id = equipo_id
        self.tipo = tipo
        self.empresa = empresa
        self.planta = planta
        self.linea = linea
        if config_inicial is None:
            config_inicial = {}
        
        # Valores iniciales
        self.ph = config_inicial.get("ph", random.uniform(*RANGOS["ph"][:2]))
        self.orp = config_inicial.get("orp", random.randint(*RANGOS["orp"][:2]))
        self.temperature = config_inicial.get("temperature", random.uniform(*RANGOS["temperature"][:2]))
        self.ppm = config_inicial.get("ppm", random.uniform(*RANGOS["ppm"][:2]))
        self.acid_tank_low = False
        self.chlorine_tank_low = False
        self.emergency_stop = False
        self.chlorine_agitation = random.choice([True, False])
        self.free_chlorine = config_inicial.get("free_chlorine", random.uniform(*RANGOS["free_chlorine"][:2]))
        
        self.fungicide_volume = config_inicial.get("fungicide_volume", random.uniform(*RANGOS["fungicide_volume"][:2]))
        self.fruit_quantity = config_inicial.get("fruit_quantity", random.randint(*RANGOS["fruit_quantity"][:2]))
        self.line_temperature = config_inicial.get("line_temperature", random.uniform(*RANGOS["line_temperature"][:2]))
        self.fungicide_concentration = config_inicial.get("fungicide_concentration", random.uniform(*RANGOS["fungicide_concentration"][:2]))
        self.tank_water_volume = config_inicial.get("tank_water_volume", random.uniform(*RANGOS["tank_water_volume"][:2]))
        
        self.runtime = datetime.now(timezone.utc).isoformat(timespec='seconds')

    def actualizar_estado(self):
        """Random walk de variables y eventos discretos."""
        self.ph += random.uniform(-RANGOS["ph"][2], RANGOS["ph"][2])
        self.ph = max(RANGOS["ph"][0], min(RANGOS["ph"][1], self.ph))
        
        self.orp += random.randint(-RANGOS["orp"][2], RANGOS["orp"][2])
        self.orp = max(RANGOS["orp"][0], min(RANGOS["orp"][1], self.orp))
        
        self.temperature += random.uniform(-RANGOS["temperature"][2], RANGOS["temperature"][2])
        self.temperature = max(RANGOS["temperature"][0], min(RANGOS["temperature"][1], self.temperature))
        
        self.ppm += random.uniform(-RANGOS["ppm"][2], RANGOS["ppm"][2])
        self.ppm = max(RANGOS["ppm"][0], min(RANGOS["ppm"][1], self.ppm))
        
        self.free_chlorine += random.uniform(-RANGOS["free_chlorine"][2], RANGOS["free_chlorine"][2])
        self.free_chlorine = max(RANGOS["free_chlorine"][0], min(RANGOS["free_chlorine"][1], self.free_chlorine))
        
        if self.tipo == "polyfungi":
            self.fungicide_volume += random.uniform(-RANGOS["fungicide_volume"][2], RANGOS["fungicide_volume"][2])
            self.fungicide_volume = max(RANGOS["fungicide_volume"][0], min(RANGOS["fungicide_volume"][1], self.fungicide_volume))
            
            self.fruit_quantity += random.randint(-RANGOS["fruit_quantity"][2], RANGOS["fruit_quantity"][2])
            self.fruit_quantity = max(RANGOS["fruit_quantity"][0], min(RANGOS["fruit_quantity"][1], self.fruit_quantity))
            
            self.line_temperature += random.uniform(-RANGOS["line_temperature"][2], RANGOS["line_temperature"][2])
            self.line_temperature = max(RANGOS["line_temperature"][0], min(RANGOS["line_temperature"][1], self.line_temperature))
            
            self.fungicide_concentration += random.uniform(-RANGOS["fungicide_concentration"][2], RANGOS["fungicide_concentration"][2])
            self.fungicide_concentration = max(RANGOS["fungicide_concentration"][0], min(RANGOS["fungicide_concentration"][1], self.fungicide_concentration))
            
            self.tank_water_volume += random.uniform(-RANGOS["tank_water_volume"][2], RANGOS["tank_water_volume"][2])
            self.tank_water_volume = max(RANGOS["tank_water_volume"][0], min(RANGOS["tank_water_volume"][1], self.tank_water_volume))
        
        if random.random() < 0.01: self.acid_tank_low = not self.acid_tank_low
        if random.random() < 0.005: self.chlorine_tank_low = not self.chlorine_tank_low
        if random.random() < 0.002: self.emergency_stop = not self.emergency_stop
        if random.random() < 0.05: self.chlorine_agitation = not self.chlorine_agitation

    def obtener_payload(self) -> Dict[str, Any]:
        """Payload con todas las variables, incluido system_time como string."""
        # ---- FECHA/HORA DEL CICLO EN FORMATO CHILENO ----
        ahora_chile = datetime.now(ZoneInfo("America/Santiago"))
        system_time_str = ahora_chile.strftime("%d-%m-%Y %H:%M")

        base = {
            "timestamp": datetime.now(timezone.utc).isoformat(timespec='microseconds'),
            "system_time": system_time_str,          # <--- NUEVO CAMPO
            "empresa": self.empresa,
            "planta": self.planta,
            "linea": self.linea,
            "equipo_id": self.id,
            "tipo": self.tipo,
            "ph": round(self.ph, 2),
            "orp": self.orp,
            "temperature": round(self.temperature, 1),
            "ppm": round(self.ppm, 2),
            "acid_tank_low": self.acid_tank_low,
            "chlorine_tank_low": self.chlorine_tank_low,
            "emergency_stop": self.emergency_stop,
            "chlorine_agitation": self.chlorine_agitation,
            "free_chlorine_concentration": round(self.free_chlorine, 2),
            "runtime": self.runtime
        }
        if self.tipo == "polyfungi":
            base.update({
                "fungicide_volume": round(self.fungicide_volume, 1),
                "fruit_quantity": self.fruit_quantity,
                "line_temperature": round(self.line_temperature, 1),
                "fungicide_concentration_fruit": round(self.fungicide_concentration, 3),
                "tank_water_volume": round(self.tank_water_volume, 1)
            })
        return base


# ---------------------------- Simulador principal ----------------------------
class SimuladorDatos:
    def __init__(self, equipos: List[Equipo], intervalo: int = INTERVALO_SEGUNDOS):
        self.equipos = equipos
        self.intervalo = intervalo
        self.contador = 0
        self.mqtt_client = self._crear_mqtt_client()

    def _crear_mqtt_client(self) -> mqtt.Client:
        client = mqtt.Client(client_id="coloide_simulator", clean_session=True)
        if MQTT_USERNAME:
            client.username_pw_set(MQTT_USERNAME, MQTT_PASSWORD)
        client.connect(MQTT_HOST, MQTT_PORT, MQTT_KEEPALIVE)
        client.loop_start()
        return client

    def generar_datos(self) -> List[Dict]:
        registros = []
        for equipo in self.equipos:
            equipo.actualizar_estado()
            registros.append(equipo.obtener_payload())
        return registros

    def imprimir_registros(self, registros: List[Dict]):
        ahora = datetime.now().strftime('%d-%m-%Y %H:%M')
        print(f"\n{'='*80}")
        print(f"Ciclo {self.contador} - {ahora}")
        print(f"{'='*80}")
        for reg in registros:
            print(f"[{reg['empresa']}/{reg['planta']}/{reg['linea']}/{reg['equipo_id']} ({reg['tipo']})] "
                  f"pH={reg.get('ph', 'N/A')} | ORP={reg.get('orp', 'N/A')} | "
                  f"Temp={reg.get('temperature', 'N/A')}°C | ppm={reg.get('ppm', 'N/A')}")
            if reg['tipo'] == 'polyfungi':
                print(f"    -> Fungicida: {reg.get('fungicide_volume',0)} L | "
                      f"Fruta: {reg.get('fruit_quantity',0)} ud | "
                      f"Temp línea: {reg.get('line_temperature',0)}°C")
        print(f"Total de equipos: {len(registros)}")

    def publicar_registros(self, registros: List[Dict]):
        for reg in registros:
            topic = (
                f"{MQTT_TOPIC_PREFIX}/{reg['empresa']}/{reg['planta']}/{reg['linea']}/"
                f"{reg['tipo']}/{reg['equipo_id']}"
            )
            payload = json.dumps(reg, ensure_ascii=True)
            self.mqtt_client.publish(topic, payload=payload, qos=1, retain=False)

    def ejecutar(self):
        print(f"Simulador iniciado. Datos cada {self.intervalo} s. (Ctrl+C para detener)")
        try:
            while True:
                inicio = time.time()
                registros = self.generar_datos()
                self.imprimir_registros(registros)
                self.publicar_registros(registros)
                self.contador += 1
                elapsed = time.time() - inicio
                time.sleep(max(0, self.intervalo - elapsed))
        except KeyboardInterrupt:
            print("\nSimulador detenido.")


# ---------------------------- Construcción de equipos ----------------------------
def construir_equipos() -> List[Equipo]:
    equipos = []
    # FruticolaSA
    equipos.append(Equipo("MAQ001", "polysani",  "FruticolaSA", "SanJoaquin", "Linea1"))
    equipos.append(Equipo("MAQ002", "polyfungi", "FruticolaSA", "SanJoaquin", "Linea1"))
    equipos.append(Equipo("MAQ003", "polysani",  "FruticolaSA", "SanJoaquin", "Linea2"))
    equipos.append(Equipo("MAQ004", "polyfungi", "FruticolaSA", "SanJoaquin", "Linea2"))
    # AgroExport
    equipos.append(Equipo("MAQ101", "polysani",  "AgroExport", "Rancagua", "Packing01"))
    equipos.append(Equipo("MAQ102", "polyfungi", "AgroExport", "Rancagua", "Packing01"))
    equipos.append(Equipo("MAQ103", "polyfungi", "AgroExport", "Rancagua", "Packing02"))
    equipos.append(Equipo("MAQ201", "polysani",  "AgroExport", "Colina",   "ProcesoPrincipal"))
    equipos.append(Equipo("MAQ202", "polyfungi", "AgroExport", "Colina",   "ProcesoPrincipal"))
    return equipos


if __name__ == "__main__":
    equipos = construir_equipos()
    simulador = SimuladorDatos(equipos, intervalo=INTERVALO_SEGUNDOS)
    simulador.ejecutar()