@plan
Feature: Plan
  Scenario: No plans yet shows an empty list
    When I open the plan list
    Then the plan list is empty

  Scenario: Creating a plan lists it
    When I open the plan list
    And I create the plan "Holiday packing"
    Then the plan list shows the plan "Holiday packing"

  Scenario: Adding a todo to a plan and completing it
    Given I have a plan "Weekend chores"
    When I open the plan list
    And I open the plan "Weekend chores"
    And I add the todo "Buy paint"
    Then the todo "Buy paint" has the status "To Do"
    When I change the status of the todo "Buy paint" to "In Progress"
    And I change the status of the todo "Buy paint" to "Done"
    Then the todo "Buy paint" has the status "Done"

  Scenario: Deleting a todo
    Given I have a plan "Weekend chores"
    And the plan "Weekend chores" has a todo "Buy paint"
    When I open the plan list
    And I open the plan "Weekend chores"
    And I delete the todo "Buy paint" confirming
    Then the plan does not show the todo "Buy paint"

  Scenario: Deleting a plan after confirming
    Given I have a plan "Weekend chores"
    When I open the plan list
    And I delete the plan "Weekend chores" confirming
    Then the plan list does not show the plan "Weekend chores"
