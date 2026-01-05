# Changelog

## [0.0.8] - 2026-01-05

- Implemented client token flow for downloads with per-transfer JWT tokens
- Added /api/v1/files/:id/download/token endpoint to get download tokens
- Added /api/v1/files/:id/download/refresh endpoint to refresh download tokens
- Modified download endpoint to require Transfer-Token header for authorization
- Each download now uses a unique JWT valid for that transfer with refresh capability

## [0.0.7] - 2026-01-05

- Implemented full user authentication system with email and password login
- Added users table to database with bcrypt password hashing
- Added /api/v1/auth/register and /api/v1/auth/login endpoints
- Updated UI login form to use email/password and authenticate via API
- JWT tokens now contain user email instead of client_id

## [0.0.6] - 2026-01-05

- Completely redesigned the UI to SeedFlow Ultimate v5.0 with dark theme, collapsible sidebar, SPA navigation, and modern design
- Integrated backend data into the UI via JSON marshaling for dynamic rendering
- Added modals for adding torrents and sources directly from the dashboard
- Implemented SweetAlert2 for beautiful delete confirmations
- Connected UI actions to backend API endpoints for full functionality

## [0.0.5] - 2026-01-05

- Enhanced dashboard with categories statistics (counts per category)
- Added full control for sources and torrents directly in the dashboard: add via modals, delete with confirmation
- Integrated sources and torrents management into the main dashboard to avoid navigation to separate pages

## [0.0.4] - 2026-01-05

- Updated server UI dashboard to include server management information: uptime, memory usage, disk free space, total torrents, and total sources
- Added /api/v1/stats endpoint for retrieving server statistics

## [0.0.3] - 2026-01-05

- Replaced React server-side rendering with jQuery and Bootstrap 5 for UI styling and client-side scripting

## [0.0.2] - 2026-01-05

- Implemented database layer with models and migrations
- Implemented hybrid classification engine with regex, learned tags, and source hints
- Implemented training and retraining logic for tag confidence model
- Implemented RSS and browser scraping engines using gofeed and chromedp
- Implemented Transmission RPC client for torrent management
- Implemented post-processor for file verification, 7z archiving, and cleanup
- Implemented Sync API Server with HTTPS support (HTTP for dev), JWT authentication, rate limiting
- Implemented Web UI Server using Gin framework with management interface
- Created server main entry point integrating all server components with scraping and post-processing goroutines
- Implemented sync client with resumable HTTP Range downloads
- Implemented GUI application using Fyne toolkit for cross-platform client
- Implemented media processor for archive verification, extraction, and ffprobe validation
- Created client main entry point with GUI and sync integration
- Added configuration management with environment variable support
- Added logging and improved error handling throughout the system

## [0.0.1] - 2026-01-05

- Designed high-level architecture with server and client components
- Designed SQLite database schema with all required tables and indexes
- Specified Sync API and Web UI API endpoints
- Created project structure and initial documentation
