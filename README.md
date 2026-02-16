# Event Management API

Una API RESTful robusta y completa construida con Go (Golang) para la gestión de eventos, usuarios y registros. Este proyecto demuestra el uso de prácticas modernas de desarrollo en Go, incluyendo autenticación JWT, manejo de bases de datos SQL y estructuración modular.

## 🚀 Características

- **Gestión de Eventos**: Crear, leer, actualizar y eliminar eventos (CRUD).
- **Autenticación de Usuarios**: Registro e inicio de sesión seguro utilizando JWT (JSON Web Tokens).
- **Inscripciones**: Los usuarios pueden registrarse y cancelar su registro a eventos.
- **Seguridad**:
    - Middleware de autenticación para rutas protegidas.
    - Hashing de contraseñas con bcrypt.
    - Validación de datos de entrada.
- **Base de Datos**: Persistencia de datos utilizando SQLite (ligero y eficiente).

## 🛠️ Tecnologías Utilizadas

- **Lenguaje**: Go (Golang)
- **Web Framework**: [Gin Gonic](https://github.com/gin-gonic/gin) (Alto rendimiento)
- **Base de Datos**: SQLite (driver `modernc.org/sqlite`)
- **Autenticación**: `golang-jwt/jwt/v5`
- **Hashing**: `bcrypt`

## 📦 Instalación y Ejecución

### Prerrequisitos
- Tener instalado Go (versión 1.20+ recomendada).

### Pasos
1. **Clonar el repositorio** (o descargar el código fuente).
2. **Instalar dependencias**:
   ```bash
   go mod download
   ```
3. **Ejecutar la aplicación**:
   ```bash
   go run main.go
   ```
   El servidor iniciará en `http://localhost:8080`.

## 🧪 Pruebas (Postman)

Se incluye una colección completa de Postman (`api_tests.postman_collection.json`) en la raíz del proyecto para probar todos los endpoints.
1. Importa el archivo JSON en Postman.
2. Ejecuta la carpeta "Authentication" primero para obtener un token.
3. El token se gestiona automáticamente en las variables de entorno de Postman para las siguientes peticiones.

## 📝 Endpoints Principales

| Método | Endpoint | Descripción | Auth |
|--------|----------|-------------|------|
| POST | `/signup` | Registrar nuevo usuario | No |
| POST | `/login` | Iniciar sesión | No |
| GET | `/events` | Listar todos los eventos | No |
| POST | `/events` | Crear un nuevo evento | Sí |
| GET | `/events/:id` | Ver detalles de un evento | No |
| PUT | `/events/:id` | Actualizar un evento (solo creador) | Sí |
| DELETE | `/events/:id` | Eliminar un evento (solo creador) | Sí |
| POST | `/events/:id/register` | Inscribirse a un evento | Sí |
| DELETE | `/events/:id/register` | Cancelar inscripción | Sí |

---
Desarrollado como parte del curso "Go - The Complete Guide".
