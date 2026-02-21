# AI Generation Prompts

The following prompts were used to guide the generation of this project:

1. **Initial Project Layout:**
   "Generate a complete production-quality REST API project in Go for a Fitness Tracker system similar to Strava/MyFitnessPal. Use clean architecture: config, models, controllers, routes, middleware, utils."

2. **Database & ORM Setup:**
   "Implement GORM models for User, Workout, Streak, and Achievement using UUID for primary keys. Setup PostgreSQL with a SQLite fallback."

3. **Core Logic - Streak Algorithm:**
   "Implement a Go function to fetch workout dates, calculate consecutive workout days (streaks), and update current/longest streaks."

4. **Authentication & Security:**
   "Implement JWT authentication middleware and controllers for user registration and login with password hashing."

5. **API Endpoints & Controllers:**
   "Create controllers for Workout CRUD, Progress statistics (time-series), and User Leaderboards (ranked by workouts or calories)."

6. **Infrastructure & Routes:**
   "Setup Gin routes, main entry point, and CORS middleware for a production-ready server."

7. **Documentation:**
   "Generate README.md, DESIGN.md, and AI_PROMPTS.md explaining the architecture and design decisions."
