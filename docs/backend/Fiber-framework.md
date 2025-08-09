# Fiber Framework Setup for the Backend

## Overview

This project is a **Go backend** using the [Fiber](https://gofiber.io) framework.  
It includes:

- A **root route** (`/`) that redirects to `/api/health`.
- A **/api/health** endpoint that serves a 3D animated solar system HTML simulation.
- A structure ready to integrate with a **React frontend** located in `app/frontend`.

---

## How Fiber Works

Fiber is an **Express.js-inspired web framework for Go**, built on top of [fasthttp](https://github.com/valyala/fasthttp) for high performance.  
Key features:

- **Routing**: Define endpoints with HTTP methods like `app.Get`, `app.Post`, etc.
- **Middleware**: Add processing layers before/after request handling.
- **Static File Serving**: Easily serve files from a directory.
- **Context API**: Access request/response data via `fiber.Ctx`.

Example:

```go
app.Get("/hello", func(c *fiber.Ctx) error {
    return c.SendString("Hello World")
})
```

## Server setup

The Server:

1. Initializes Fiber:

```go
app := fiber.New()
```

2. Redirects the root to `/api/health`:

```go
app.Get("/", func(c *fiber.Ctx) error {
    return c.Redirect("/api/health")
})
```

3. Serves the solar system HTML at `/api/health`:

```go
app.Get("/health", func(c *fiber.Ctx) error {
    return c.Type("html").SendString(html)
})
```

4. Serves static files from `frontend` directory:

```go
app.Static("/", "../frontend/build")
```

5. Listens on the port provided by the environment variable `PORT`:

```go
port := os.Getenv("PORT")
if port == "" {
    port = "33333"
}
log.Fatal(app.Listen(":" + port))
```

## Expandin the Application

You can expand this backend by:

- Adding more endpoints like:

```go
app.Get("/api/data", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{"message": "Hello API"})
})
```

- Serving APIs for frontend use (e.g., /api/users, /api/products).

- Integrating databases (PostgreSQL, MongoDB, etc.).

- Adding middleware (authentication, logging, rate-limiting).

- Serving additional static assets from frontend/build after React build.

## Adding Frontend stuff with React

The frontend folder is where the frontend applicatin should reside.
To add React to the project, run the following commands:

1. Navigate to the frontend folder:

```sh
cd app/frontend
```

2. Initialize a new React project:

```sh
npx create-react-app .
```

3. Run the React in dev mode:

```sh
npm start
```
