# RealWorld Vue & Golang Social App

A full-stack RealWorld social application built with a **Go (Fiber v3)** backend API and a **Vue** frontend.

## Project Structure

- `backend/api` — Go Fiber v3 REST API with JWT authentication, validation, and Swagger UI documentation.
- `frontend` — Vue client application.

## Getting Started (Backend)

```bash
cd backend/api
cp .env.example .env
go run main.go
```

Once running, Swagger API documentation is available at `/swagger/index.html`.
