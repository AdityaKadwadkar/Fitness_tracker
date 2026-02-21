# System Design & Architecture

## Clean Architecture
The project follows a modular clean architecture pattern:
- **Models:** Define the domain entities and database schema.
- **Controllers:** Handle HTTP requests, validate input, and call business logic.
- **Routes:** Orchestrate the mapping between URLs and controllers.
- **Middleware:** Cross-cutting concerns like Authentication (JWT) and CORS.
- **Utils:** Reusable business logic (Streak calculation) and technical helpers (JWT).

## Database Design
- **UUIDs:** Used for all primary keys to ensure global uniqueness and security.
- **Time-Series Optimization:** The `workouts` table uses composite indexes on `(user_id, date)` for fast retrieval.
- **Denormalization:** The `streaks` table maintains real-time stats to optimize progress queries.
- **Portability (CGO-free):** We use `github.com/glebarez/sqlite` (a pure Go implementation of SQLite) to ensure the project runs on Windows, macOS, and Linux without requiring a C compiler.

## Streak Algorithm
The streak algorithm in `utils/streak.go`:
1. Fetches the latest workouts for a user.
2. Normalizes dates to UTC midnight for consistent comparison.
3. Checks if the last workout was within the last 24 hours (or today).
4. Iterates through sorted workout days to count consecutive unique dates.
5. Updates the persistent `streaks` record to optimize future queries.

## Performance Strategies
- **Aggregations:** Use GORM's aggregation functions (`SUM`, `COUNT`) directly in the database.
- **Filtering:** Use indexed date fields for time-windowed queries (e.g., "last 7 days").
