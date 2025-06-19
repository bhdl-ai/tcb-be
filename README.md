# TCB Backend API

A comprehensive backend API for database schema extraction, AI-powered data analysis, and business intelligence features. Built with Go, Echo framework, and GORM.

## Features

### 🗃️ Database Schema Extraction
- **Multi-database support**: MySQL and PostgreSQL
- **Schema introspection**: Extract complete database schemas including tables, columns, and metadata
- **Table data extraction**: Fetch paginated table data with flexible filtering
- **Connection caching**: Optimized database connections with 30-minute cache

### 🤖 AI-Powered Analytics
- **Schema Analysis**: AI-driven database schema analysis and recommendations
- **ETL Operations**: Intelligent Extract, Transform, Load operations
- **Feature Selection**: AI-assisted feature selection for machine learning
- **Model Training**: Automated model training with AI guidance
- **Code Cleaning**: AI-powered code optimization and cleaning
- **Model Explanation**: Interpretable AI model explanations

### 📊 Business Intelligence
- **Dynamic Charting**: Generate charts from customer and product data
- **Real-time Analytics**: Live data visualization with automatic refresh
- **Feature Mapping**: Automatic feature detection and chart type suggestion

### 💬 Thread Management
- **Conversation Threads**: Manage AI conversation sessions
- **History Tracking**: Complete conversation history with searchable threads
- **Real-time Streaming**: Server-sent events for real-time AI responses

### 📁 File Management
- **File Upload**: Secure file upload with metadata
- **Storage Service**: Centralized file storage management

### 🏥 Health Monitoring
- **Health Checks**: Application health monitoring
- **API Documentation**: Comprehensive Swagger/OpenAPI documentation

## Prerequisites

- [Go 1.24+](https://golang.org/dl/)
- PostgreSQL database
- AI service endpoint (configured via `AI_BASE_URL`)

## Installation

### 1. Clone the Repository
```bash
git clone <repository-url>
cd tcb-be
```

### 2. Environment Configuration
Copy the example environment file and configure your settings:

```bash
cp env.example .env
```

Configure the following environment variables:
```env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=bhdl
POSTGRES_PASSWORD=bhdl
POSTGRES_DB=bhdl
AI_BASE_URL=https://ai.bhdl.tech
```

### 3. Database Setup
Start the PostgreSQL database using Docker Compose:

```bash
docker-compose up -d db
```

### 4. Generate API Documentation
```bash
make swagger
```

### 5. Build the Application
```bash
make build-all
```

### 6. Run the Application
```bash
make run-api
```

The API server will start on port `8080`. Access the Swagger documentation at `http://localhost:8080/api/swagger/index.html`.

## API Endpoints

### Schema Extraction
- `POST /api/schema-extract` - Extract complete database schema
- `POST /api/schema-extract/table` - Extract table data with pagination

### AI Services
- `GET /api/ai/info` - Get AI service information
- `POST /api/ai/inference` - Run AI inference
- `POST /api/ai/schema-analyze` - AI-powered schema analysis (SSE)
- `POST /api/ai/etl` - AI-guided ETL operations (SSE)
- `POST /api/ai/feature-select` - AI feature selection (SSE)
- `POST /api/ai/model-train` - AI model training (SSE)
- `POST /api/ai/explain` - Model explanation (SSE)
- `POST /api/ai/code-clean` - AI code cleaning (SSE)

### Business Intelligence
- `POST /api/chart` - Generate dynamic charts from data

### Thread Management
- `GET /api/thread` - List conversation threads
- `POST /api/thread` - Create new thread
- `GET /api/thread/{thread_id}/history` - Get thread conversation history

### File Management
- `POST /api/storage/file` - Upload files

### Product & Customer Management
- `GET /api/product` - List products
- `GET /api/customer` - List customers
- `GET /api/category` - List categories

### Health & Documentation
- `GET /api/health` - Health check endpoint
- `GET /api/swagger/*` - API documentation

## Architecture

The application follows a clean architecture pattern with the following layers:

- **Controllers** (`cmd/api/controller/`): HTTP request handlers
- **Services** (`pkg/service/`): Business logic layer
- **Repositories** (`pkg/repository/`): Data access layer
- **DTOs** (`pkg/dto/`): Data transfer objects
- **Models** (`pkg/model/`): Database entities
- **Adapters** (`pkg/adapter/`): External service integrations

## Key Technologies

- **Framework**: Echo v4 - High performance HTTP framework
- **ORM**: GORM - Feature-rich ORM for Go
- **Dependency Injection**: Samber/do v2
- **Database Drivers**: MySQL and PostgreSQL support
- **API Documentation**: Swagger/OpenAPI with echo-swagger
- **Configuration**: Viper for configuration management
- **Validation**: Go Playground Validator
- **Logging**: Structured logging with slog

## Development

### Available Make Commands

```bash
make swagger      # Generate Swagger documentation
make build-all    # Build the application
make run-api      # Run the API server
```

### Project Structure

```
tcb-be/
├── cmd/                    # Application commands
│   └── api/               # API server implementation
├── pkg/                   # Package library
│   ├── adapter/          # External service adapters
│   ├── common/           # Shared utilities and types
│   ├── config/           # Configuration management
│   ├── connection/       # Database connections
│   ├── dto/              # Data transfer objects
│   ├── enum/             # Enumerations
│   ├── mapper/           # Data mappers
│   ├── model/            # Database models
│   ├── repository/       # Data access layer
│   └── service/          # Business logic layer
├── docs/                 # Generated documentation
├── compose.yml           # Docker Compose configuration
├── Makefile             # Build automation
└── README.md            # This file
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is part of the TCB Hackathon.
