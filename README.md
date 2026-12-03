
# User API - Go REST API

API REST desarrollada en **Go** para gestionar usuarios mediante operaciones CRUD. Utiliza Gin como framework web, GORM como ORM y MySQL como sistema de gestión de bases de datos.

El proyecto está preparado para ejecutarse mediante **Docker Compose**.

## Tecnologías utilizadas

- **Go:** lenguaje de programación.
- **Gin:** framework para crear la API REST.
- **GORM:** ORM para interactuar con la base de datos.
- **MySQL 8.0:** sistema de gestión de bases de datos.
- **Docker y Docker Compose:** contenedorización y despliegue.

## Funcionalidades

La API permite realizar las siguientes operaciones:

| Método | Endpoint | Descripción |
|---|---|---|
| GET | `/ping` | Comprobar el estado de la API |
| POST | `/users` | Crear un usuario |
| GET | `/users` | Obtener todos los usuarios |
| GET | `/users/:id` | Obtener un usuario por ID |
| PUT | `/users/:id` | Actualizar un usuario |
| DELETE | `/users/:id` | Eliminar un usuario |

## Modelo de usuario

Cada usuario contiene los siguientes campos:

| Campo | Descripción |
|---|---|
| `id` | Identificador único generado por la base de datos |
| `name` | Nombre |
| `surname` | Apellido |
| `email` | Correo electrónico único |

## Instalación y ejecución

### Requisitos previos

- [Go](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- Docker Compose

### 1. Clonar el repositorio

```bash
git clone https://github.com/AdrianGarciaMesa/user-api.git
cd user-api
```

### 2. Configurar las variables de entorno

Crear un archivo `.env` en la raíz del proyecto tomando como referencia el archivo `.env.example`.

Modificar las credenciales según el entorno. No compartir ni subir el archivo `.env` a GitHub.

### 3. Iniciar el proyecto

Ejecutar el siguiente comando:

```bash
docker compose up -d --build
```

Docker Compose construirá la imagen de la API, iniciará MySQL y pondrá en marcha el servidor.

La API estará disponible en:

```text
http://localhost:8080
```

### 4. Comprobar el funcionamiento

Realizar una petición GET a:

```http
GET http://localhost:8080/ping
```

Respuesta esperada:

```json
{
  "message": "pong"
}
```

### 5. Detener el proyecto

```bash
docker compose down
```

Este comando detiene y elimina los contenedores, pero conserva los datos de MySQL en el volumen persistente.

## Ejemplos de uso

### Crear un usuario

**Petición:**

```http
POST http://localhost:8080/users
Content-Type: application/json
```

**Body:**

```json
{
  "name": "Adrian",
  "surname": "Test",
  "email": "adrian@test.com"
}
```

### Actualizar un usuario

**Petición:**

```http
PUT http://localhost:8080/users/1
Content-Type: application/json
```

**Body:**

```json
{
  "name": "Adrian",
  "surname": "Actualizado",
  "email": "adrian2@test.com"
}
```

## Seguridad

El proyecto incorpora diferentes medidas de seguridad:

- Validación de los datos recibidos.
- Protección frente a Mass Assignment mediante DTOs.
- Limitación del tamaño de las peticiones HTTP.
- Gestión de errores HTTP.
- Restricciones de unicidad para el correo electrónico.
- Configuración de secretos mediante variables de entorno.
- Configuración de tiempos límite del servidor.

## Autor

Proyecto desarrollado por **Adrián** como ejercicio práctico de desarrollo backend con Go, bases de datos y Docker.