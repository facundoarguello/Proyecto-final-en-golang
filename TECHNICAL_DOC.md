# Documentación Técnica del Proyecto

## 1. Arquitectura del Sistema

La aplicación sigue una arquitectura modular en Go, utilizando el framework **Gin**. El diseño separa claramente las responsabilidades en capas:

- **Routes (`/routes`)**: Definición de endpoints y handlers HTTP. Responsables de leer la petición, validar entradas y llamar a la capa de lógica/persistencia.
- **Models (`/models`)**: Definición de estructuras de datos (`User`, `Event`) y lógica de negocio. Actualmente implementa un patrón similar a *Active Record*, donde los propios modelos encapsulan métodos para interactuar con la base de datos (ej. `models.SaveUser`).
- **Middleware (`/middlewares`)**: Lógica transversal, principalmente autenticación y verificación de JWT.
- **Utils (`/utils`)**: Funciones auxiliares para manejo de JWT y hashing de contraseñas.
- **Database (`/db`)**: Abstracción de la conexión a SQLite y funciones genéricas (`ExecuteQuery`, `Insert`) para simplificar las consultas.

*Nota: Se observa una estructura incipiente para implementar el Patrón Repositorio en `/repositories`, lo cual mejoraría la testabilidad y desacoplamiento en futuras iteraciones.*

## 2. Esquema de Base de Datos (SQLite)

El sistema utiliza tres tablas principales relacionadas entre sí. La inicialización y creación de tablas se maneja en `db/db.go`.

### 2.1 Tabla: `users`
Almacena la información de credenciales de los usuarios.
- **id**: `INTEGER PRIMARY KEY AUTOINCREMENT`
- **email**: `TEXT NOT NULL` (Único identificador para login)
- **password**: `TEXT NOT NULL` (Almacenada como hash bcrypt, no en texto plano)

### 2.2 Tabla: `events`
Contiene los detalles de los eventos creados.
- **id**: `INTEGER PRIMARY KEY AUTOINCREMENT`
- **name**: `TEXT NOT NULL`
- **description**: `TEXT NOT NULL`
- **location**: `TEXT NOT NULL`
- **datetime**: `DATETIME NOT NULL`
- **user_id**: `INTEGER` (Clave foránea hacia `users.id`. Indica el creador/dueño del evento)

### 2.3 Tabla: `registrations`
Tabla intermedia para gestionar la relación muchos-a-muchos entre usuarios y eventos (asistentes).
- **id**: `INTEGER PRIMARY KEY AUTOINCREMENT`
- **event_id**: `INTEGER` (FK -> `events.id`)
- **user_id**: `INTEGER` (FK -> `users.id`)

## 3. Flujo de Autenticación y Autorización

### 3.1 Registro y Login
1. El usuario envía credenciales (`email`, `password`) al endpoint `/signup` o `/login`.
2. **Utils**: `utils.HashPassword` se usa para hashear la contraseña antes de guardarla.
3. **Login**: Se verifica la contraseña con `utils.ComparePassword` (bcrypt).
4. **JWT**: Si es válido, se genera un token JWT firmado (`HS256`) que contiene el `userId` y `email` como claims, con una expiración definida (ej. 2 horas).

### 3.2 Protección de Rutas (Middleware)
El middleware `Authenticate` (`middlewares/auth.go`) intercepta las peticiones a rutas protegidas:
1. Extrae el token del header `Authorization`.
2. Valida la firma y expiración del token usando `utils.VerifyJWT`.
3. Si es válido, extrae el `userId` del token y lo inyecta en el contexto de Gin (`c.Set("userId", userId)`).
4. Los handlers posteriores pueden acceder al ID del usuario autenticado de forma segura.

## 4. Decisiones de Diseño Clave

### 4.1 Manejo de Errores y Tipos
- Se utiliza `defer statement.Close()` y `defer rows.Close()` rigurosamente para prevenir fugas de memoria en la conexión a la base de datos.
- Las consultas SQL utilizan *prepared statements* (`?`) para prevenir inyección SQL.

### 4.2 Genericidad en Consultas DB
El paquete `db` implementa funciones genéricas (`ExecuteQuery[T]`) que aceptan una función transformadora. Esto permite mapear filas de SQL a structs de Go de manera flexible y reutilizable, reduciendo el código repetitivo.

## 5. Próximos Pasos (Deuda Técnica)

1. **Migración a Repositorios**: Mover la lógica de acceso a datos de los modelos a la capa de repositorios para separar completamente la persistencia de la lógica de negocio.
2. **Configuración**: Mover secretos (como la clave de firma JWT) y configuraciones de DB a variables de entorno (`.env`).
3. **Validación**: Ampliar las validaciones de entrada en los handlers para casos borde más complejos.
