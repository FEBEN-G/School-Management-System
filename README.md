# School Management System

Enterprise-grade School Management System built with Golang backend and modern frontend. Supports hybrid offline-first operation with cloud synchronization.

## Project Status

**Phase 1: System Analysis & Architecture Design** ✅

## Features

- User & Role Management (super_admin, school_admin, principal, accountant, teacher, student, parent, support)
- Student & Teacher Management
- Class, Section & Subject Management
- Attendance Tracking (offline-first)
- Timetable Management
- Exams & Grading System
- Fees & Payment Processing (Chapa, Telebirr, Bank Transfer, Cash)
- Announcements & Notifications
- Offline-First Sync Engine
- PDF Report Generation

## Architecture

- **Backend**: Golang (Gin framework)
- **Database**: PostgreSQL
- **Cache**: Redis
- **Storage**: DigitalOcean Spaces / AWS S3
- **Frontend**: React (TypeScript) - Coming in Phase 6

## Project Structure

```
school-management-system/
├── backend/
│   ├── cmd/server/        # Application entry point
│   ├── configs/           # Configuration files
│   ├── internal/          # Internal packages
│   │   ├── auth/          # Authentication module
│   │   ├── users/         # User management
│   │   ├── students/      # Student management
│   │   ├── teachers/      # Teacher management
│   │   ├── classes/       # Class/section/subject management
│   │   ├── attendance/   # Attendance tracking
│   │   ├── exams/         # Exam management
│   │   ├── grades/        # Grade management
│   │   ├── payments/      # Payment processing
│   │   ├── announcements/ # Announcements
│   │   ├── sync/          # Sync engine
│   │   └── utils/         # Utility functions
│   ├── migrations/        # Database migrations
│   ├── models/            # Data models
│   └── routes/            # Route definitions
├── docs/                  # Documentation
├── deploy/                # Deployment scripts
└── tests/                 # Test files
```

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Redis (optional for Phase 2+)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/FEBEN-G/School-Management-System.git
cd School-Management-System/backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## Development Phases

- **Phase 1**: System Analysis & Architecture Design ✅
- **Phase 2**: Authentication & User Management
- **Phase 3**: Core Modules (Students, Teachers, Classes, Attendance)
- **Phase 4**: Grading, Exams, & Reporting
- **Phase 5**: Finance & Payment Module
- **Phase 6**: Deployment, Sync Engine, Messaging & Final Delivery

## API Documentation

API documentation will be available at `/api/v1/docs` (Swagger) once implemented.

## Testing

Run tests:
```bash
go test ./...
```

## License

[Add your license here]

## Contributing

[Add contributing guidelines here]

## Support

For issues and questions, please open an issue on GitHub.



