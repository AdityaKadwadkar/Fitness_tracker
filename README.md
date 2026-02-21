# Fitness Tracker API

A production-quality REST API built with Go for tracking workouts, fitness progress, streaks, and leaderboards.

## Documentation
- [Design & Implementation Detail](DESIGN.md)
- [AI Generation Prompts](AI_PROMPTS.md)

## Tech Stack

- **Language:** Go (Golang)
- **Framework:** Gin
- **Database:** PostgreSQL (Primary), SQLite (Pure Go / CGO-free Fallback)
- **ORM:** GORM
- **Authentication:** JWT
- **ID Generation:** UUID v4

## Database Schema

- **Users:** Stores user profiles and encrypted credentials.
- **Workouts:** Time-series optimized logs for various physical activities.
- **Streaks:** Real-time tracking of current and longest workout streaks.
- **Achievements:** Records personal bests and milestones.

## API Endpoints

### Auth
- `POST /register`: Create a new user account.
- `POST /login`: Generate JWT token.

### Workouts
- `POST /workouts`: Log a new activity.
- `GET /workouts`: List all user workouts.
- `GET /workouts/:id`: Get workout details.
- `DELETE /workouts/:id`: Remove a workout log.

### Progress & Leaderboard
- `GET /progress`: View aggregated stats and 7-day trends.
- `GET /leaderboard`: See top performers by total workouts or calories.

## How to Run

1. **Prerequisites:**
   - Install Go 1.21+
   - (Optional) PostgreSQL server

2. **Environment Variables:**
   - `DATABASE_URL`: Connection string (e.g., `host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable`)
   - `JWT_SECRET`: Secret key for token signing.
   - `PORT`: Server port (default: 8080).

3. **Install Dependencies:**
   ```bash
   go mod tidy
   ```

4. **Run Server:**
    ```bash
    go run main.go
    ```
    *(Note: This uses a pure Go SQLite driver, so no C compiler is needed!)*

## Example Requests

### Register
```json
POST /register
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

### Log Workout
```json
POST /workouts
{
  "type": "running",
  "duration_minutes": 45,
  "calories": 500,
  "distance_km": 8.5
}
```
