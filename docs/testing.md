# Testing

## Overview

Testing includes unit tests, integration tests, and manual testing.

Minimum coverage: 70%

## Unit Tests

Run with `go test ./...`

Cover:

- Database models and queries

- Classification logic

- Tag extraction

- Training calculations

- API handlers

## Integration Tests

- Test with real Transmission daemon

- Test scraping with mock RSS/websites

- Test post-processing with sample files

- Test sync API with client

## Manual Testing

- End-to-end: Add source, scrape, download, archive, sync

- UI testing: All web UI functions

- Client GUI: Download and extraction

## Test Data

Use test database separate from development.

Mock external services for unit tests.

## Quality Rules Testing

- Verify deterministic classification

- Test idempotent operations

- Ensure no duplicates

- Check atomic file moves

- Test crash recovery
