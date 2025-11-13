# Scrafty - Instagram Bot Detector

**Scrafty** es una aplicación para analizar cuentas de Instagram y determinar si los perfiles parecen genuinos o generados por bots.  
La aplicación extrae la lista de seguidores de un usuario, analiza la distribución de los primeros dígitos de los seguidores y la compara con la **Ley de Benford**, mostrando los resultados en una gráfica interactiva en el frontend.

---
## Datos del Grupo
Universidad Central del Ecuador

Facultad de Ingeniería y ciencias aplicadas

Programación para dispositivos móviles

### Integrantes Grupo 4:
- Liberio Willian
- Pillajo Mateo
- Sillo Esteban
- Nuñez Carlos

## Características

- Scraping de seguidores de cuentas de Instagram usando Playwright.
- Scraping de datos de seguidores con Go y ChromeDP.
- Análisis estadístico según la Ley de Benford.
- Visualización de los datos en frontend React.
- Comparación entre distribución real y esperada de Benford.
- Multiplataforma: backend en Go y Python, frontend en React.

---

## Requisitos

- Go 1.24.0+
- Python 3.13+
- Node.js / Javascript
- Session ID de Instagram en `.env` de la carpeta `playwright`

---

## Inicializar Servicios

### 1. Playwright (Scraper Python)

1. Ir al directorio:

```bash
cd playwright
```

2. Crear y activar el entorno virtual:

```bash
python -m venv .venv
.venv/Scripts/activate   # Windows
# source .venv/bin/activate  # Linux / macOS
```

3. Instalar dependencias:

```bash
pip install -r requirements.txt
```

4. Inicializar el servicio:

```bash
uvicorn instagram_scraper:app --reload --port 8000
```

> ⚠️ Asegúrate de que el `.env` contenga tu `INSTAGRAM_SESSIONID` válido.

---

### 2. ChromeDP (Scraper Go)

1. Ir al directorio:

```bash
cd scrafty
```

2. Inicializar el servicio:

```bash
go run ./app/main.go
```

> Esto inicia el backend en Go en `localhost:8080`.

---

### 3. Frontend (React)

1. Ir al directorio:

```bash
cd frontend/scrafty
```

2. Instalar dependencias:

```bash
npm install
# o npm i
```

3. Inicializar el servicio:

```bash
npm run dev
```

> Por defecto, el frontend correrá en `http://localhost:5173`.

---

## Uso

1. Abrir el frontend en el navegador.
2. Ingresar el nombre de usuario de Instagram que deseas analizar.
3. (Opcional) Ingresar el número máximo de seguidores a analizar.
4. Hacer click en **Analizar**.
5. Ver la gráfica de Benford y la comparación con los datos reales, así como un resumen de usuarios y total de seguidores analizados.


---

## Notas

* Se recomienda usar **Edge o Chrome** en modo headless para la extracción de datos con ChromeDP.
* Playwright requiere un **Session ID válido** para autenticarse en Instagram y evitar bloqueos.
* Los datos de seguidores se guardan en un CSV llamado `usuarios.csv` en la carpeta del backend Go.

