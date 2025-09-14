# 1337b04rd - Anonymous Imageboard

![бекулумба](тяги-бархатные.gif)

A modern take on classic imageboards with a hacker aesthetic, implementing secure and efficient communication through a RESTful API.

## Learning Objectives
- REST API development and best practices
- Authentication and cookie management
- S3 storage integration
- SQL operations with PostgreSQL
- Hexagonal Architecture implementation
- Structured logging with slog
- Test-driven development
- Frontend template integration
- Concurrent programming basics

## Abstract
This project implements a simple yet powerful means of communication through an imageboard platform. Building on the legacy of early internet forums while incorporating modern features, 1337b04rd provides a unique communication experience that combines anonymity with personality through Rick and Morty character avatars.

## Context
This project pays homage to the early days of internet communication, when bulletin boards and forums were the primary means of online interaction. While early textboards were limited to ASCII art like:

```
  ╱|、
(˚ˎ 。7  
 |、˜〵          
じしˍ,)ノ
```

1337b04rd advances this concept by supporting image uploads while maintaining the classic anonymous board structure that made these platforms so popular.

## Technical Stack

### Core Components
- **Backend**: Go (1.21+)
- **Database**: PostgreSQL
- **Storage**: S3-compatible service
- **External API**: Rick and Morty API
- **Templates**: HTML with Go template engine

## Features

### User Experience
- **Anonymous Access**: No registration required
- **Session Management**: Browser-based sessions using secure cookies
- **Unique Avatars**: Automatically assigned Rick and Morty character avatars
- **Customizable Names**: Users can change their display names

### Content Management
- **Post Creation**: Title, text, and optional image uploads
- **Comment System**: Reply to posts and other comments
- **Auto-Archiving**: 
  - Posts without comments: 10 minutes
  - Posts with comments: 15 minutes after last comment
- **Image Support**: Secure image upload and storage in S3

### Architecture
The project implements Hexagonal Architecture (Ports and Adapters pattern):

```
┌────────────────────────────────────────┐
│              Domain Layer              │
│                                        │
│ ┌──────────────────────────────────┐   │
│ │         Business Logic           │   │
│ │  - Post Management               │   │
│ │  - Comment Management            │   │
│ │  - Session Handling              │   │
│ └──────────────────────────────────┘   │
│                                        │
└─────────────┬──────────────┬───────────┘
              │              │
    ┌─────────▼────┐   ┌─────▼─────────┐
    │   Adapters   │   │     Ports     │
    │ - PostgreSQL │   │ - Repository  │
    │ - S3 Storage │   │ - Storage     │
    │ - Rick&Morty │   │ - Service     │
    └──────────────┘   └───────────────┘
```

## Installation

### Method 1: Direct Build

1. Build the application:
```bash
go build -o 1337b04rd ./cmd/1337b04rd
```

2. Usage:
```bash
./1337b04rd [--port <N>]
```

Options:
- `--help`: Show usage information
- `--port N`: Specify port number

### Method 2: Docker Deployment

1. Build and start all services using Docker Compose:
```bash
docker-compose up --build
```

This will start:
- The 1337b04rd application
- PostgreSQL database
- MinIO S3 storage

2. For development, you can start specific services:
```bash
# Start only dependencies (database and S3)
docker-compose up -d postgres minio

# Start the application with hot reload
docker-compose up 1337b04rd
```

3. Configuration:
Environment variables can be configured in the `docker-compose.yml` file:
```yaml
environment:
  - DATABASE_URL=postgresql://user:password@postgres:5432/1337b04rd?sslmode=disable
  - S3_ENDPOINT=minio:9000
  - S3_ACCESS_KEY=your_access_key
  - S3_SECRET_KEY=your_secret_key
  - S3_BUCKET=your_bucket_name
  - S3_USE_SSL=false
  - PORT=8080
```

4. Access the application:
- Web interface: http://localhost:8080
- MinIO Console: http://localhost:9001
- PostgreSQL: http://localhost:5432

## Testing
The project maintains a minimum 20% test coverage, focusing on core functionalities:

```bash
go test -v ./...
```

Test coverage includes:
- Core business logic
- Database operations
- S3 storage integration
- Session management
- API client functionality

## Project Structure
```
.
├── Dockerfile
├── LICENSE
├── README.md
├── cmd
│   └── 1337b04rd
│       └── main.go
├── cookies.txt
├── docker-compose.yml
├── go.mod
├── go.sum
├── init.sql
├── internal
│   ├── adapter
│   │   ├── api
│   │   │   └── rick_and_morty_client.go
│   │   ├── aws
│   │   │   └── s3_storage.go
│   │   └── database
│   │       ├── postgres_repository.go
│   │       └── user_repository.go
│   ├── core
│   │   ├── config
│   │   │   └── config.go
│   │   ├── context
│   │   │   └── keys.go
│   │   ├── handlers
│   │   │   ├── archive_handler.go
│   │   │   ├── helpers.go
│   │   │   ├── post_handler.go
│   │   │   ├── post_models.go
│   │   │   ├── profile_handler.go
│   │   │   └── user_handler.go
│   │   ├── middleware
│   │   │   └── session.go
│   │   ├── models
│   │   │   └── models.go
│   │   └── service
│   │       ├── cleanup_service.go
│   │       ├── comment_service.go
│   │       ├── comment_service_profile.go
│   │       ├── post_service.go
│   │       ├── post_service_profile.go
│   │       ├── session_service.go
│   │       └── user_service.go
│   └── port
│       ├── api_client.go
│       ├── repository.go
│       ├── service.go
│       └── storage.go
├── templates
│   ├── archive-post.html
│   ├── archive.html
│   ├── catalog.html
│   ├── create-post.html
│   ├── error.html
│   ├── post.html
│   └── profile.html
└── test
    ├── api
    │   └── rnm_api.go
    ├── comment_service_test.go
    ├── mocks
    │   ├── comment_service.go
    │   ├── mocks.go
    │   ├── post_service.go
    │   ├── repository.go
    │   ├── storage.go
    │   └── user_service.go
    ├── post_service_test.go
    ├── service
    │   ├── comment_service_test.go
    │   ├── post_service_test.go
    │   └── user_service_test.go
    └── user_service_test.go
```

## Templates
1. `catalog.html`: Main thread listing
2. `archive.html`: Archived threads
3. `post.html`: Individual thread view
4. `archive-post.html`: Archived thread view
5. `error.html`: Error page
6. `create-post.html`: Thread creation

## Logging
Comprehensive logging using `log/slog`:
- Info level: Standard operations
- Warning level: Potential issues
- Error level: Critical failures
- Structured context information

## Code Standards
- Code follows `gofumpt` formatting
- No unexpected panics or exits
- Clear error messages
- Graceful error handling
- External packages limited to database interactions