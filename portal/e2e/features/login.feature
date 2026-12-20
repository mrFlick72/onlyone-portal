Feature: Login
  Scenario: The E2E Account signs in and lands on the home page
    Given I am not signed in
    When I sign in with the E2E Account
    Then I am on the home page
