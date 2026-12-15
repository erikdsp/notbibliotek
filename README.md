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

## Development

The development environment uses Docker Compose with support for running the frontend and backend locally during development.

Environment-specific configuration is managed through environment variables and separate Docker Compose configurations. Common development and administrative operations are provided through Makefile targets.

## Deployment

Production images are built through GitHub Actions and published to the GitHub Container Registry (GHCR).

Deployment is manually initiated for a specific application release. The deployment process handles image retrieval, database migrations, application startup and distribution of administrative tools.

Development and production share a common command interface for application management, logging and password management, with environment-specific behavior handled by the underlying configuration and scripts.

## License

Notbibliotek is proprietary software. All rights reserved.

See [LICENSE](LICENSE) for details.
