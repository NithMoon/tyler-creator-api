# 🎧 Tyler-API: Music Management System

Esta es una API REST profesional construida en **Go** diseñada bajo principios de arquitectura limpia y escalable. El proyecto gestiona un catálogo de canciones, integrando persistencia en **PostgreSQL** y manejo de datos complejos mediante **JSONB**.

## 🏗️ Arquitectura del Proyecto
El proyecto sigue un patrón de diseño en capas para garantizar el desacoplamiento y la facilidad de pruebas:

- **Transport**: Maneja el protocolo HTTP y la comunicación con el exterior.
- **Service**: Capa de lógica de negocio y validaciones (el "cerebro").
- **Store**: Implementación de persistencia con SQL puro, utilizando interfaces para facilitar el mocking.
- **Models**: Estructuras de datos compartidas y lógica de escaneo de base de datos.

## 📋 Requisitos
- Go 1.19 o superior
- PostgreSQL 12 o superior
- (Opcional) Make

## 🔧 Configuración
1. Clona el repositorio
2. Copia el archivo de entorno: `cp .env.example .env`
3. Edita `.env` con tus credenciales de PostgreSQL
4. Crea la base de datos en PostgreSQL (ej. `createdb tyler_discography`)
5. Ejecuta la aplicación: `go run cmd/api/main.go`

## 🛠️ Instalación
```bash
git clone https://github.com/NithMoon/tyler-creator-api.git
cd tyler-creator-api
# Configurar .env (ver .env.example)
go run cmd/api/main.go
---
##**Estructura del proyecto (más detalle)**
```markdown
## 📁 Estructura de directorios
    /cmd/api # Punto de entrada
    /internal # Código privado
    /transport # Handlers HTTP
    /service # Lógica de negocio
    /store # Acceso a datos
    /model # Estructuras de datos
---
 
## 📡 Endpoints
| Método | Ruta               | Descripción                | Ejemplo de cuerpo (JSON) |
|--------|--------------------|----------------------------|--------------------------|
| GET    | /canciones         | Obtener todas              | -                        |
| POST   | /canciones         | Crear una canción          | `{"album_id":1,"titulo":"Mi canción","duracion_segundos":180,"artistas_invitados":["Artista1"]}` |
| GET    | /canciones/{id}    | Obtener una                | -                        |
| PUT    | /canciones/{id}    | Actualizar                 | `{"titulo":"Nuevo título"}` |
| DELETE | /canciones/{id}    | Eliminar                   | -                        |

### Ejemplo con curl
```bash
curl -X POST http://localhost:8080/canciones \
  -H "Content-Type: application/json" \
  -d '{"album_id":1,"titulo":"Mi canción","duracion_segundos":180,"artistas_invitados":["Artista1"]}'

## 📄 Licencia
MIT © [Ricardo_TEX]
