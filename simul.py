#!/usr/bin/env python3
"""
Simulador de datos para el proyecto Coloide - PolyNatural.
Genera variables de proceso para múltiples equipos (PolySani o Poly Fungi),
con rangos realistas y evolución gradual (random walk).
Cada equipo usa el identificador jerárquico PLANTA-AREA-PROCESO-EQUIPO y
publica en MQTT un payload con las variables del proceso.

Escenario piloto Requinoa:
- Planta REQ con áreas COS, CRD y LC1.
- Procesos HID1, HID2, VLD, CPT y POZ.
- Equipos PSO y PFM.
Total 9 equipos (polysani y polyfungi).
"""

import json
import os
import random
import time
from datetime import datetime, timezone
from typing import Dict, Any, List, Optional

try:
    import paho.mqtt.client as mqtt
except ImportError as exc:
    raise SystemExit(
        "Falta dependencia paho-mqtt. Instala con: pip install -r requirements.txt"
    ) from exc

# ---------------------------- Configuración ----------------------------
INTERVALO_SEGUNDOS = 5          # Frecuencia de generación de datos

MQTT_HOST = os.getenv("MQTT_HOST", "localhost")
MQTT_PORT = int(os.getenv("MQTT_PORT", "1883"))
MQTT_KEEPALIVE = int(os.getenv("MQTT_KEEPALIVE", "60"))
MQTT_USERNAME = os.getenv("MQTT_USER", os.getenv("MQTT_USERNAME", "coloide"))
MQTT_PASSWORD = os.getenv("MQTT_PASSWORD", "")
MQTT_TOPIC_PREFIX = os.getenv("MQTT_TOPIC_PREFIX", "kinco2")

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
    "tank_water_volume": (100, 1000, 10)
}

# ---------------------------- Clase Equipo (jerárquica) ----------------------------
class Equipo:
    """Representa un equipo con todos sus metadatos y estado actual."""
    def __init__(self, planta: str, area: str, proceso: str, equipo: str,
                 tipo: str, empresa: str = "PolyNatural",
                 config_inicial: Optional[Dict] = None):
        self.planta = planta
        self.area = area
        self.proceso = proceso
        self.equipo = equipo
        self.id = f"{planta}-{area}-{proceso}-{equipo}"
        self.tipo = tipo   # "polysani" o "polyfungi"
        self.empresa = empresa
        if config_inicial is None:
            config_inicial = {}
        
        # Valores iniciales dentro de rangos o desde config
        self.ph = config_inicial.get("ph", random.uniform(*RANGOS["ph"][:2]))
        self.orp = config_inicial.get("orp", random.randint(*RANGOS["orp"][:2]))
        self.temperature = config_inicial.get("temperature", random.uniform(*RANGOS["temperature"][:2]))
        self.acid_tank_low = False
        self.chlorine_tank_low = False
        self.emergency_stop = False
        self.chlorine_agitation = random.choice([True, False])
        self.free_chlorine = config_inicial.get("free_chlorine", random.uniform(*RANGOS["free_chlorine"][:2]))
        
        # Variables específicas de Poly Fungi
        self.fungicide_volume = config_inicial.get("fungicide_volume", random.uniform(*RANGOS["fungicide_volume"][:2]))
        self.fruit_quantity = config_inicial.get("fruit_quantity", random.randint(*RANGOS["fruit_quantity"][:2]))
        self.line_temperature = config_inicial.get("line_temperature", random.uniform(*RANGOS["line_temperature"][:2]))
        self.fungicide_concentration = config_inicial.get("fungicide_concentration", random.uniform(*RANGOS["fungicide_concentration"][:2]))
        self.tank_water_volume = config_inicial.get("tank_water_volume", random.uniform(*RANGOS["tank_water_volume"][:2]))
        
        # Fecha de encendido fija
        self.runtime = datetime.now(timezone.utc).isoformat(timespec='seconds')

    def actualizar_estado(self):
        """Aplica random walk a las variables continuas y eventos discretos."""
        # Variables comunes
        self.ph += random.uniform(-RANGOS["ph"][2], RANGOS["ph"][2])
        self.ph = max(RANGOS["ph"][0], min(RANGOS["ph"][1], self.ph))
        
        self.orp += random.randint(-RANGOS["orp"][2], RANGOS["orp"][2])
        self.orp = max(RANGOS["orp"][0], min(RANGOS["orp"][1], self.orp))
        
        self.temperature += random.uniform(-RANGOS["temperature"][2], RANGOS["temperature"][2])
        self.temperature = max(RANGOS["temperature"][0], min(RANGOS["temperature"][1], self.temperature))
        
        self.free_chlorine += random.uniform(-RANGOS["free_chlorine"][2], RANGOS["free_chlorine"][2])
        self.free_chlorine = max(RANGOS["free_chlorine"][0], min(RANGOS["free_chlorine"][1], self.free_chlorine))
        
        # Variables específicas de Poly Fungi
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
        
        # Eventos discretos (probabilidades)
        if random.random() < 0.01:
            self.acid_tank_low = not self.acid_tank_low
        if random.random() < 0.005:
            self.chlorine_tank_low = not self.chlorine_tank_low
        if random.random() < 0.002:
            self.emergency_stop = not self.emergency_stop
        if random.random() < 0.05:
            self.chlorine_agitation = not self.chlorine_agitation

    def obtener_payload(self) -> Dict[str, Any]:
        """Devuelve el payload con jerarquía y variables codificadas."""
        ahora = datetime.now(timezone.utc).isoformat(timespec='microseconds')
        variables = {
            "PH": round(self.ph * 100),
            "ORP": round(self.orp * 100),
            "TEMP": round(self.temperature * 100),
            "CL": round(self.free_chlorine * 100),
            "PPM": round(self.free_chlorine * 100),
            "FUN1": round(self.fungicide_concentration * 100, 1),
            "FUN2": round(self.fungicide_concentration * 60, 1),
            "APA": round(random.uniform(0, 2), 2),
            "FRU": self.fruit_quantity,
            "NVA": 0 if self.acid_tank_low else 100,
            "NVC": 0 if self.chlorine_tank_low else 100,
            "VOL": round(self.tank_water_volume * 100),
            "H2O": ahora,
            "UPT": self.runtime,
            "EMG": self.emergency_stop,
            "AGT": self.chlorine_agitation,
        }
        return {
            "timestamp": ahora,
            "empresa": self.empresa,
            "planta": self.planta,
            "area": self.area,
            "proceso": self.proceso,
            "equipo": self.equipo,
            "equipo_id": self.id,
            "tipo": self.tipo,
            "system_time": ahora,
            "mensaje": "Paro de emergencia" if self.emergency_stop else "Operación normal",
            "d": variables,
        }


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
        """Actualiza todos los equipos y devuelve sus payloads."""
        registros = []
        for equipo in self.equipos:
            equipo.actualizar_estado()
            registros.append(equipo.obtener_payload())
        return registros

    def imprimir_registros(self, registros: List[Dict]):
        """Imprime en consola los registros de forma legible."""
        print(f"\n{'='*80}")
        print(f"Ciclo {self.contador} - {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        print(f"{'='*80}")
        for reg in registros:
            # Resumen compacto por equipo
            d = reg['d']
            print(f"[{reg['equipo_id']} ({reg['tipo']})] "
                  f"pH={d.get('PH', 0) / 100:.2f} | ORP={d.get('ORP', 0) / 100:.0f} | "
                  f"Temp={d.get('TEMP', 0) / 100:.1f}°C")
            if reg['tipo'] == 'polyfungi':
                print(f"    -> FUN1={d.get('FUN1', 0)} ppm | FRU={d.get('FRU', 0)} ud | "
                      f"VOL={d.get('VOL', 0) / 100:.1f}")
        print(f"Total de equipos: {len(registros)}")

    def publicar_registros(self, registros: List[Dict]):
        for reg in registros:
            topic = f"{MQTT_TOPIC_PREFIX}/{reg['equipo_id']}"
            payload = json.dumps(reg, ensure_ascii=True)
            self.mqtt_client.publish(topic, payload=payload, qos=1, retain=False)

    def ejecutar(self):
        """Bucle infinito generando datos cada intervalo."""
        print(f"Simulador iniciado. Generando datos cada {self.intervalo} segundos. (Presiona Ctrl+C para detener)")
        try:
            while True:
                inicio = time.time()
                registros = self.generar_datos()
                self.imprimir_registros(registros)
                self.publicar_registros(registros)
                self.contador += 1
                elapsed = time.time() - inicio
                sleep_time = max(0, self.intervalo - elapsed)
                time.sleep(sleep_time)
        except KeyboardInterrupt:
            print("\nSimulador detenido por el usuario.")


# ---------------------------- Construcción de los equipos (jerarquía) ----------------------------
def construir_equipos() -> List[Equipo]:
    """Crea la lista de equipos usando la jerarquía piloto de Requinoa."""
    return [
        Equipo("REQ", "COS", "HID1", "PSO", "polysani"),
        Equipo("REQ", "COS", "HID1", "PFM", "polyfungi"),
        Equipo("REQ", "COS", "HID2", "PSO", "polysani"),
        Equipo("REQ", "COS", "HID2", "PFM", "polyfungi"),
        Equipo("REQ", "CRD", "HID1", "PSO", "polysani"),
        Equipo("REQ", "CRD", "HID1", "PFM", "polyfungi"),
        Equipo("REQ", "LC1", "VLD", "PSO", "polysani"),
        Equipo("REQ", "LC1", "CPT", "PSO", "polysani"),
        Equipo("REQ", "LC1", "POZ", "PFM", "polyfungi"),
    ]


if __name__ == "__main__":
    equipos = construir_equipos()
    simulador = SimuladorDatos(equipos, intervalo=INTERVALO_SEGUNDOS)
    simulador.ejecutar()