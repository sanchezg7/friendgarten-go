# BDD Testing for Thinking-of-U-Go

This directory contains Behavior-Driven Development (BDD) tests for the Thinking-of-U-Go application using the Godog framework.

## Overview

The tests use the Gherkin syntax (Given/When/Then) to describe the expected behavior of the application in a human-readable format. The test suite currently focuses on testing the notification scheduling functionality.

## Test Structure

- `features/`: Contains Gherkin feature files that describe the expected behavior
  - `notification_scheduling.feature`: Tests for scheduling notifications
- `notification_test.go`: Contains the step definitions and test implementation

## Running the Tests

To run the BDD tests:

```bash
cd test
go test -v
```

## Feature: Notification Scheduling

The notification scheduling feature tests the following scenarios:

1. **Schedule a notification for a user**: Verifies that a notification can be successfully scheduled for a user and stored in the repository with the correct attributes.

2. **Schedule a notification with empty title**: Verifies that attempting to schedule a notification with an empty title results in an appropriate error.

3. **Schedule a notification with empty body**: Verifies that attempting to schedule a notification with an empty body results in an appropriate error.

4. **Schedule a notification for non-existent user**: Verifies that attempting to schedule a notification for a user that doesn't exist results in an appropriate error.

## Implementation Details

The test implementation uses mocks for:

1. **User Repository**: To simulate user data storage and retrieval
2. **Notification Repository**: To simulate notification storage and verify that notifications are correctly stored

The tests verify that:
- Notifications are correctly stored in the repository
- Notifications have the correct user ID, title, and body
- Notifications have a valid sent_at timestamp
- Appropriate errors are returned for invalid inputs

## Adding New Tests

To add new tests:

1. Create a new feature file in the `features/` directory or add scenarios to existing feature files
2. Implement the step definitions in `notification_test.go` or create a new test file
3. Run the tests to verify they work correctly