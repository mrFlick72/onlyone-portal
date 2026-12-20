@tagging
Feature: Tagging
  Scenario: An expense tag appears only under Expense
    Given I have an expense tag "Groceries"
    And I have a revenue tag "Salary"
    When I open the tag management page
    Then the Expense tags list the tag "Groceries"
    When I open the Revenue tags
    Then the Revenue tags list the tag "Salary"
    And the Revenue tags do not list the tag "Groceries"

  Scenario: Renaming a tag
    Given I have an expense tag "Groceries"
    When I open the tag management page
    And I rename the tag "Groceries" to "Supermarket"
    Then the Expense tags list the tag "Supermarket"
    And the Expense tags do not list the tag "Groceries"

  Scenario: Deleting a tag
    Given I have an expense tag "Groceries"
    And I have an expense tag "Transport"
    When I open the tag management page
    And I delete the tag "Groceries" confirming
    Then the Expense tags list the tag "Transport"
    And the Expense tags do not list the tag "Groceries"
