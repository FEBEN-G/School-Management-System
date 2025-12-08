# Deployment

## Local Sync Server (School)

Deployment will use Docker Compose for easy installation on school machines.

### Components
- Local API service
- Local Postgres
- Redis (optional)
- File storage folder
- Background worker

### Default Configuration
- Port: 8080
- Setup wizard for initial configuration

## Cloud Deployment

### Cloud Sync Service
- Hosted on DigitalOcean / AWS
- Managed Postgres
- DigitalOcean Spaces or S3 for file storage
- Managed Redis

### CI/CD
- GitHub Actions for automated deployment
- Multi-stage builds
- Automated migrations
- Health checks

## Docker

Docker Compose files will be provided for:
- Local development
- Local Sync Server installation
- Cloud deployment (optional)

## Environment Variables

See `.env.example` for required environment variables.



