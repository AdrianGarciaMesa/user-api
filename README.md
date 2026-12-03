# User API - Go REST API

## Descripción

API REST desarrollada en Go para gestionar usuarios mediante operaciones CRUD. Utiliza Gin como framework web, GORM como ORM y MySQL como sistema de gestión de bases de datos.

El proyecto está preparado para ejecutarse mediante Docker Compose.

## Tecnologías utilizadas

- **Go:** lenguaje de programación.
- **Gin:** framework para crear la API REST.
- **GORM:** ORM para interactuar con la base de datos.
- **MySQL 8.0:** sistema de base de datos.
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

- `id`: identificador único generado por la base de datos.
- `name`: nombre.
- `surname`: apellido.
- `email`: correo electrónico único.

## Instalación y ejecución

### Requisitos

- Docker Desktop.
- Docker Compose.

### Clonar el repositorio

```bash
git clone URL_DEL_REPOSITORIO
cd user-api
```

### Configuración

Configurar las variables de entorno necesarias en el archivo `.env`, siguiendo las variables utilizadas por el proyecto. No compartir credenciales reales.

### Iniciar el proyecto

```bash
docker compose up -d --build
```

La API estará disponible en:

`http://localhost:8080`

### Comprobar el funcionamiento

Realizar una petición GET a:

`http://localhost:8080/ping`

Respuesta esperada:

```json
{
  "message": "pong"
}
```

### Detener el proyecto

```bash
docker compose down
```

## Ejemplos de uso

### Crear un usuario

**POST** `/users`

```json
{
  "name": "Adrian",
  "surname": "Test",
  "email": "adrian@test.com"
}
```

### Actualizar un usuario

**PUT** `/users/1`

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

Proyecto desarrollado por Adrián como ejercicio práctico de desarrollo de una API REST con Go, MySQL y Docker.