Feature: User Management
  As a client application
  I want to manage users through the API
  So that I can create, read, update, and delete user records

  Background:
    Given the user service is running

  Scenario: Create a new user successfully
    When I send a POST request to "/api/users" with:
      """
      {
        "name": "John Doe",
        "email": "john.doe@example.com",
        "age": 30
      }
      """
    Then the response status should be 200
    And the response should contain:
      """
      {
        "id": 1,
        "name": "John Doe",
        "email": "john.doe@example.com",
        "age": 30
      }
      """

  Scenario: Create user with invalid data
    When I send a POST request to "/api/users" with:
      """
      {
        "name": "",
        "email": "invalid-email",
        "age": -5
      }
      """
    Then the response status should be 400

  Scenario: Get an existing user
    Given a user exists with:
      """
      {
        "name": "Jane Smith",
        "email": "jane.smith@example.com",
        "age": 25
      }
      """
    When I send a GET request to "/api/users/1"
    Then the response status should be 200
    And the response should contain:
      """
      {
        "id": 1,
        "name": "Jane Smith",
        "email": "jane.smith@example.com",
        "age": 25
      }
      """

  Scenario: Get non-existent user
    When I send a GET request to "/api/users/999"
    Then the response status should be 500
    And the response should contain error "user with ID 999 not found"

  Scenario: Update an existing user
    Given a user exists with:
      """
      {
        "name": "Bob Wilson",
        "email": "bob.wilson@example.com",
        "age": 35
      }
      """
    When I send a PUT request to "/api/users/1" with:
      """
      {
        "name": "Bob Wilson Jr",
        "age": 36
      }
      """
    Then the response status should be 200
    And the response should contain:
      """
      {
        "id": 1,
        "name": "Bob Wilson Jr",
        "email": "bob.wilson@example.com",
        "age": 36
      }
      """

  Scenario: Delete an existing user
    Given a user exists with:
      """
      {
        "name": "Alice Johnson",
        "email": "alice.johnson@example.com",
        "age": 28
      }
      """
    When I send a DELETE request to "/api/users/1"
    Then the response status should be 200
    And the response should contain:
      """
      {
        "message": "User with ID 1 deleted successfully"
      }
      """

  Scenario: Delete non-existent user
    When I send a DELETE request to "/api/users/999"
    Then the response status should be 500
    And the response should contain error "user with ID 999 not found"
