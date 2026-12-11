# DeNetHome

DeNetHome es un sistema de análisis de tráfico de red y detección de amenazas orientado a entornos domésticos. El proyecto monitoriza los dispositivos conectados a la red local, analiza el tráfico generado, consulta distintas fuentes de inteligencia de amenazas y presenta los resultados mediante una interfaz web intuitiva.

El objetivo principal es proporcionar al usuario doméstico una visión clara del estado de seguridad de su red, identificando dispositivos, analizando comunicaciones externas y notificando posibles riesgos detectados.

---

## Trabajo Fin de Grado

Este proyecto ha sido desarrollado como Trabajo Fin de Grado del Grado en Ingeniería Informática de la Universidad de Zaragoza.

**Título:** Sistema de análisis de tráfico de red y detección de amenazas en redes domésticas

**Autor:** Jorge Hernández Aznar

**Director:** Ricardo Julio Rodríguez Fernández

---

## Características

- Descubrimiento automático de dispositivos mediante ARP.
- Identificación de fabricantes mediante direcciones MAC.
- Captura y análisis de tráfico de red.
- Evaluación de reputación de IPs mediante:
    - VirusTotal
    - AbuseIPDB
    - Neutrino API

- Sistema de puntuación de riesgo.
- Métrica global de salud de la red.
- Alertas por correo electrónico y Telegram.
- Interfaz web para visualización y gestión.

---

## Capturas de pantalla

### Dashboard principal

![Dashboard](docs/images/dashboard.png)

### Dispositivos

![Devices](docs/images/devices.png)

### Análisis de tráfico

![Traffic](docs/images/threats.png)

### Configuraciones

![Alerts](docs/images/settings.png)

---

# Puesta en marcha

## Requisitos

- Docker
- Docker Compose
- Acceso de administrador al equipo anfitrión
- Acceso a una interfaz de red compatible con captura de paquetes

---

## 1. Clonar el repositorio

```bash
git clone https://github.com/hachejorge/denethome.git
cd denethome
```

---

## 2. Crear el fichero de configuración

```bash
cp .env.example .env
```

---

## 3. Configurar el entorno

Editar el fichero `.env`:

```bash
nano .env
```

### Variables obligatorias

#### Interfaz de red

```env
IFACE=wlp2s0
```

Puede consultarse mediante:

```bash
ip link
```

---

#### Red local

```env
LOCAL_NET=192.168.1.0/24
```

Puede consultarse mediante:

```bash
ip route
```

---

#### VirusTotal

Crear una cuenta y obtener una API Key:

https://www.virustotal.com/

Configurar:

```env
VIRUSTOTAL_API_KEY=...
```

---

#### AbuseIPDB

Crear una cuenta y obtener una API Key:

https://www.abuseipdb.com/

Configurar:

```env
ABUSEIPDB_API_KEY=...
```

---

#### Neutrino API

Crear una cuenta y obtener las credenciales:

https://www.neutrinoapi.com/

Configurar:

```env
NEUTRINO_API_USER=...
NEUTRINO_API_KEY=...
```

---

#### Gmail (opcional)

Generar una App Password desde la cuenta de Google:

https://myaccount.google.com/apppasswords

Configurar:

```env
NOTIFY_GMAIL_FROM=usuario@gmail.com
NOTIFY_GMAIL_APP_PASS=...
```

---

#### Telegram (opcional)

Crear un bot utilizando:

https://t.me/BotFather

Configurar:

```env
NOTIFY_TELEGRAM_BOT_TOKEN=...
NOTIFY_TELEGRAM_CHAT_ID=...
```

---

## 4. Desplegar el sistema

Desde la raíz del proyecto:

```bash
docker compose up -d
```

Verificar el estado:

```bash
docker compose ps
```

---

## 5. Iniciar y detener el sistema

Detener:

```bash
docker compose stop
```

Iniciar:

```bash
docker compose start
```

Eliminar contenedores:

```bash
docker compose down
```

---

## 6. Acceder al portal web

Desde el equipo anfitrión:

```text
http://localhost
```

o

```text
http://localhost:80
```

Desde cualquier otro dispositivo conectado a la misma red:

```text
http://IP_DEL_SERVIDOR
```

Por ejemplo:

```text
http://192.168.1.100
```

---

## Arquitectura [![Diagrama de aquitectura](https://gitdiagram.com/diagram-badge.svg)](https://gitdiagram.com/hachejorge/denethome-tfg?utm_source=readme&utm_medium=badge)

El sistema está compuesto por tres servicios principales:

- **Agent**: captura y analiza el tráfico de red. Desarrollado en Go.
- **API**: expone la información almacenada y gestiona la lógica de negocio. Desarrollado en Go.
- **Frontend**: interfaz web para el usuario. Desarrollado en Angular.

Todos los componentes se ejecutan mediante contenedores Docker y comparten una base de datos SQLite persistente.

---

## Licencia

Este proyecto se distribuye bajo licencia MIT.
