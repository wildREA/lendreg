# Lendreg

A lending registry with an Astro frontend and a Go backend backed by Oracle DB.

---

## Architecture

**Frontend**
- Astro app in [src/](src) with pages in [src/pages/](src/pages), UI components in [src/components/](src/components), and client scripts in [public/scripts/](public/scripts).
- Communicates with the Go API and listens to server-sent events for live updates.

**Backend**
- Go service in [data-access/](data-access).
- HTTP routes defined in [data-access/main.go](data-access/main.go).
- Handlers in [data-access/handlers/](data-access/handlers).
- Middleware helpers in [data-access/middleware/](data-access/middleware).
- Oracle DB connection in [data-access/db/connection.go](data-access/db/connection.go).
- Centralized SQL in [data-access/db/querystorage.go](data-access/db/querystorage.go).
- Domain models in [data-access/domain/](data-access/domain).

---

## API Workflow (used paths only)

### Lends
- **GET** `/api/lends` → fetch current lends  
  Handler: `GetLendsRequestHandler`  
  Domain: `domain.Lend`
- **POST** `/api/lend` → create a lend (JWT-protected)  
  Handler: `SendLendRequestHandler`  
  Domain: `domain.Lend`

Flow:
1. Validate request method and JSON payload.
2. Resolve `student_id` and `selection_id` from DB.
3. Check for existing open lend.
4. Insert lend and broadcast SSE event.

### Returns
- **GET** `/api/returns` → fetch returned lends  
  Handler: `GetReturnsRequestHandler`  
  Domain: `domain.Lend`
- **POST** `/api/return` → add return date (JWT-protected)  
  Handler: `SendReturnHandler`  
  Domain: `domain.Lend`
- **POST** `/api/revert` → remove return date (JWT-protected)  
  Handler: `RevertReturnHandler`  
  Domain: `domain.Lend`
- **POST** `/api/delete` → delete returned lend (JWT-protected)  
  Handler: `DeleteReturnHandler`  
  Domain: `domain.Lend`

Flow:
1. Validate request method and JSON payload.
2. Check if return exists.
3. Update or delete return record.
4. Broadcast SSE event.

### Overdue
- **GET** `/api/overdue` → fetch overdue lends  
  Handler: `GetOverdueRequestHandler`  
  Domain: `domain.Lend`

### Auth
- **POST** `/api/login` → verify credentials and set JWT cookie  
  Handler: `LoginHandler`  
  Domain: `domain.LoginRequest`, `domain.UserAuth`
- **POST** `/api/register` → register user and set JWT cookie  
  Handler: `RegisterHandler`  
  Domain: `domain.RegisterRequest`
- **POST** `/api/logout` → clear JWT cookie  
  Handler: `LogoutHandler`
- **GET** `/api/session` → verify JWT validity  
  Handler: `SessionHandler`

### Admin
- **POST** `/api/admin` → method verification only (JWT-protected)  
  Handler: `AdminHandler`

### Server-Sent Events
- **GET** `/sse` → SSE stream for live updates  
  Handler: `SSEHandler`

---

## Backend Handlers and Domains

### Lend and Return handlers
Located in [data-access/handlers/lends.go](data-access/handlers/lends.go) and [data-access/handlers/returns.go](data-access/handlers/returns.go).  
These handlers read and write lend records using `domain.Lend` from [data-access/domain/lend.go](data-access/domain/lend.go).

### Overdue handler
Located in [data-access/handlers/overdue.go](data-access/handlers/overdue.go).  
Reads overdue lends using `domain.Lend`.

### Auth handlers
Located in [data-access/handlers/users.go](data-access/handlers/users.go).  
Use:
- `domain.LoginRequest` and `domain.UserAuth` for login.
- `domain.RegisterRequest` for registration.

### Admin handler
Located in [data-access/handlers/admin.go](data-access/handlers/admin.go).  
Only checks method and returns.

### SSE handler
Located in [data-access/handlers/sse.go](data-access/handlers/sse.go).  
Broadcasts `update` events when lends/returns change.

---

## JWT Authentication

Implemented in [data-access/jwt-authentication/jwt.go](data-access/jwt-authentication/jwt.go):

- `CreateJwtToken()` signs a JWT with `JWT_KEY` and stores it in an `HttpOnly` cookie named `token`.
- `ProtectedHandler()` wraps handlers to require a valid JWT cookie.
- `ValidateJWTFromRequest()` parses and verifies the JWT.
- `ClearJwtToken()` removes the cookie on logout.

JWT is used for:
- `/api/lend`, `/api/return`, `/api/revert`, `/api/delete`, `/api/admin`.

---

## Middleware

Located in [data-access/middleware/](data-access/middleware):

- `CORS()` in [data-access/middleware/cors.go](data-access/middleware/cors.go)  
  Adds CORS headers and handles preflight `OPTIONS`.  
  Allowed origin: `http://localhost:4321`.

- Request validators and helpers in [data-access/middleware/errors.go](data-access/middleware/errors.go)  
  Includes:
  - `DebugFetch()` for test error responses.
  - Method checks (`VerifyIsGetMethod`, `VerifyIsPostMethod`).
  - Shared DB scan and validation helpers.

- Password/key hashing and registration in [data-access/middleware/auth.go](data-access/middleware/auth.go).

---

## HTTP Wiring (main.go)

Routes are registered in [data-access/main.go](data-access/main.go) using:

- `logRequest()` → logs method and path.
- `CORS()` → CORS middleware wrapper.
- `ProtectedHandler()` → JWT guard on secured endpoints.

Example chain:
```
logRequest(CORS(ProtectedHandler(handler)))
```

---

## SQL Query Storage

All SQL is centralized in [data-access/db/querystorage.go](data-access/db/querystorage.go).  
Handlers call `db.Query`, `db.QueryRow`, or `db.Exec` with these constants.

This keeps SQL separate from handler logic and avoids duplication.