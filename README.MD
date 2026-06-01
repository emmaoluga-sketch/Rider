# 🚗 Rider

A ride-sharing backend API built with **Go**, designed with clean service-oriented architecture. Handles authentication, driver/rider profiles, real-time location tracking, ride requests, and vehicle management.

---

## Architecture

```
cmd/
  main.go                  → entrypoint, wires services & routes
services/
  auth/                    → registration, login, JWT
  driver/                  → driver profiles, location, ride acceptance
  rider/                   → rider profiles, ride requests, ratings
  ride/                    → ride lifecycle, active ride listing
  vehicle/                 → full CRUD for vehicles
shared/
  db/                      → sqlc-generated queries & models
  middleware/              → JWT auth middleware
  utils/                   → bcrypt, JSON responder, env loader
db/
  migrations/              → goose SQL migrations
  queries/                 → raw SQL for sqlc
```

Each service follows the same pattern: **DTO → Service → Handler → Router**.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.26 |
| Router | Chi v5 |
| Database | PostgreSQL 16 |
| Cache / Geo | Redis 7 (GeoSearch, Streams, Hashes) |
| ORM | sqlc (type-safe, generated) |
| Migrations | Goose |
| Auth | JWT (HS256) + bcrypt |
| Docs | Swagger (swag + http-swagger) |
| Containers | Docker Compose |

---

## Database Schema

```
users
  ├── id (UUID PK)
  ├── email (unique)
  ├── password (bcrypt)
  ├── phone_number
  ├── role (rider | driver | admin)
  └── is_active

driver_profiles
  ├── id (UUID PK)
  ├── user_id → users(id)
  ├── full_name, profile_picture
  ├── license_number (unique)
  ├── citizenship_id
  ├── is_verified, status (OFFLINE | AVAILABLE | ON_TRIP)
  ├── current_lat, current_lng
  └── rating, total_rides

rider_profiles
  ├── id (UUID PK)
  ├── user_id → users(id)
  ├── full_name, profile_picture
  ├── rating
  └── emergency_contact

vehicles
  ├── id (UUID PK)
  ├── driver_id → driver_profiles(id)
  ├── vehicle_type (BIKE | CAR | SUV)
  ├── brand, model, color
  ├── plate_number (unique)
  └── is_active

rides
  ├── id (UUID PK)
  ├── rider_id, driver_id
  ├── pickup_lat/lng, dropoff_lat/lng
  ├── status (searching → accepted → arrived → in_progress → completed | cancelled)
  ├── estimated_fare, final_fare
  └── requested_at, accepted_at, started_at, completed_at, cancelled_at
```

---

## API Endpoints

### Auth (public)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Register with email, password, role |
| `POST` | `/api/v1/auth/login` | Login, returns JWT token |

### Drivers (protected)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/drivers/profile` | Create driver profile |
| `PUT` | `/api/v1/drivers/location` | Update GPS location (stored in Redis Geo) |
| `POST` | `/api/v1/drivers/accept` | Accept a ride (transactional) |
| `GET` | `/api/v1/drivers/nearby` | Find nearby drivers by lat/lng/radius |

### Riders (protected)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/riders/profile` | Create rider profile |
| `PUT` | `/api/v1/riders/profile` | Update rider profile |
| `POST` | `/api/v1/riders/request` | Request a ride (creates ride + publishes to Redis Stream) |
| `POST` | `/api/v1/riders/rating` | Update rider rating |

### Rides (public)

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/rides/active` | List all active rides |

### Vehicles (protected)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/vehicles/` | Register a vehicle |
| `GET` | `/api/v1/vehicles/` | Get vehicle by ID |
| `GET` | `/api/v1/vehicles/by-driver` | Get vehicles by driver |
| `PUT` | `/api/v1/vehicles/` | Update vehicle details |
| `PATCH` | `/api/v1/vehicles/status` | Toggle vehicle active status |
| `DELETE` | `/api/v1/vehicles/` | Delete a vehicle |

### Swagger

Interactive API docs at `GET /swagger/*` when the server is running.

---

## How Redis is Used

- **`drivers:locations`** — Redis Geo set for real-time driver positions. `GeoAdd` on location update, `GeoSearchLocation` for nearby driver queries.
- **`ride:pickup`** — Geo set for active ride pickup points.
- **`ride:<ride_id>`** — Hash storing ride metadata (rider_id, status) with 5-minute TTL.
- **`ride_requests`** — Redis Stream for publishing new ride request events (for future consumer/matching workers).

---

## Getting Started

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- [Goose](https://github.com/pressly/goose) (migration tool)

### 1. Clone

```bash
git clone https://github.com/sudankdk/Rider.git
cd Rider
```

### 2. Start PostgreSQL & Redis

```bash
docker compose up -d
```

### 3. Run Migrations

```bash
make migrate-up
```

### 4. Run the Server

```bash
make run
```

Server starts on `http://localhost:8080`. Swagger UI at `http://localhost:8080/swagger/index.html`.

---

## Example Requests

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"secret123","role":"rider"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"secret123"}'

# Create rider profile (use token from login)
curl -X POST http://localhost:8080/api/v1/riders/profile \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"name":"John Doe","emergency_contact":"+1234567890"}'

# Request a ride
curl -X POST http://localhost:8080/api/v1/riders/request \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"pickup_location":{"lat":26.67,"lng":87.28},"dropoff_location":{"lat":26.68,"lng":87.30}}'

# Update driver location
curl -X PUT http://localhost:8080/api/v1/drivers/location \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"lat":26.67,"lng":87.28}'
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `DB_URL` | `postgres://localhost:5432/rider?sslmode=disable` | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `JWT_SECRET` | — | Secret key for JWT signing |
| `RIDER_PORT` | `8080` | Server port |

---

## License

Apache 2.0
