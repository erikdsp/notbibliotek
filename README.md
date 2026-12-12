# Orchestra Sheet Music Library

A web-based library for organizing sheet music. Version management is an important feature, especially for orchestras that produce their own music and arrangements. The library maps instruments to parts and connects songs to concerts/setlists. This makes the system flexible while keeping it intuitive for the user. An overall design goal is to make the system easy to use, both for musicians and admin/librarians. The project is based on a real use case and also serves a learning purpose.  

## Implementation

The backend is written in Go with PostgreSQL and an OpenAPI-defined REST API. The frontend is built with React, TypeScript, TanStack Query and shadcn/ui, using Vite for development and builds.

The application runs in Docker Compose with Caddy as a web server and reverse proxy. Database migrations are managed using golang-migrate, and testing, image builds and release publication are automated through GitHub Actions.

## Status

The project is approaching MVP and is being prepared for initial deployment and testing.  

## Documentation

The project uses an API-first design approach. The API documentation serves as the source of truth for the API contract and is used to guide implementation as well as to generate Swagger UI.

- [API Documentation](docs/openapi.yaml)
- [Product Description](docs/product.md)
- [Database Schema](docs/database-schema.md)
- [Domain Model](docs/domain-model.md)

## Get Started

### Prerequisites

- Docker
- Go (for password hash generation)

### Setup

Clone the repository:

```bash
git clone https://github.com/erikdsp/notbibliotek.git
cd notbibliotek
```

Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Configure the database credentials, allowed origins and session cookie settings for your environment.  

Generate the initial passwords (requires Go):

```bash
make setup-passwords
```

### Run the application

Start the entire application using Docker Compose:

```bash
make up
```

The application is available at:

```text
http://localhost:8081
```

Swagger UI is available at:

```text
http://localhost:8081/docs
```

To rebuild the application images after source code changes:

```bash
make rebuild
```

To stop the application:

```bash
make down
```

## Password Rotation

The following commands apply to the local development environment.  

If running the API outside Docker, stop it before rotating the password and restart it manually afterwards.  

```bash
make musician-password-rotate
make admin-password-rotate
```

Existing sessions for the affected access type are invalidated.
