Feature: Notification Scheduling
  As a system administrator
  I want to schedule notifications for users
  So that users can receive timely information

  Scenario: Schedule a notification for a user
    Given a user with ID 1 exists in the system
    When I schedule a notification with title "Test Notification" and body "This is a test notification"
    Then the notification should be stored in the repository
    And the notification should have the correct user ID, title, and body
    And the notification should have a sent_at timestamp

  Scenario: Schedule a notification with empty title
    Given a user with ID 1 exists in the system
    When I schedule a notification with title "" and body "This is a test notification"
    Then I should receive an error "notification title cannot be empty"

  Scenario: Schedule a notification with empty body
    Given a user with ID 1 exists in the system
    When I schedule a notification with title "Test Notification" and body ""
    Then I should receive an error "notification body cannot be empty"

  Scenario: Schedule a notification for non-existent user
    Given a user with ID 999 does not exist in the system
    When I schedule a notification with title "Test Notification" and body "This is a test notification"
    Then I should receive an error containing "failed to find user"