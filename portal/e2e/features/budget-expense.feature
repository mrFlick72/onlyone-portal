@budget
Feature: Budget Expense
  Scenario: Adding a tagged expense for the current month lists it with the tag value and in the month total
    Given I have an expense tag "food"
    When I open the Budget Expense page
    And I add an expense of "12.50" noted "Pizza" tagged "food"
    Then the expense list shows the expense "Pizza" of "12.50" tagged "food"
    And the month total is "12.50"

  Scenario: Editing an expense
    Given I have an expense tag "food"
    And I have an expense of "12.50" noted "Pizza" tagged "food" today
    When I open the Budget Expense page
    And I change the expense "Pizza" to the amount "20.00" and the note "Burger"
    Then the expense list shows the expense "Burger" of "20.00" tagged "food"
    And the expense list does not show the expense "Pizza"
    And the month total is "20.00"

  Scenario: Deleting an expense
    Given I have an expense tag "food"
    And I have an expense of "12.50" noted "Pizza" tagged "food" today
    And I have an expense of "3.00" noted "Coffee" tagged "food" today
    When I open the Budget Expense page
    And I delete the expense "Pizza" confirming
    Then the expense list shows the expense "Coffee" of "3.00" tagged "food"
    And the expense list does not show the expense "Pizza"
    And the month total is "3.00"

  Scenario: Filtering expenses by tag
    Given I have an expense tag "food"
    And I have an expense tag "transport"
    And I have an expense of "12.50" noted "Pizza" tagged "food" today
    And I have an expense of "2.40" noted "Bus ticket" tagged "transport" today
    When I open the Budget Expense page
    Then the expense list shows the expense "Bus ticket" of "2.40" tagged "transport"
    When I filter the expenses by the tag "food"
    Then the expense list shows the expense "Pizza" of "12.50" tagged "food"
    And the expense list does not show the expense "Bus ticket"
    And the month total is "12.50"

  Scenario: Adding and deleting a revenue
    Given I have a revenue tag "salary"
    And I have a revenue of "1000.00" noted "Wage" tagged "salary" today
    When I open the Revenue page
    And I add a revenue of "100.00" noted "Bonus" tagged "salary"
    Then the revenue list shows the revenue "Bonus" of "100.00" tagged "salary"
    And the revenue total is "1100.00"
    When I delete the revenue "Bonus" confirming
    Then the revenue list shows the revenue "Wage" of "1000.00" tagged "salary"
    And the revenue list does not show the revenue "Bonus"
    And the revenue total is "1000.00"

  Scenario: Creating a scheduled expense
    When I open the Scheduled Expense list
    And I create the scheduled expense "Rent" of "450.00" on day "5"
    And I go back to the Scheduled Expense list
    Then the Scheduled Expense list shows "Rent" on day "5" as "Monthly" of "450.00" and "Active"

  Scenario: Attaching a file to an expense and downloading it
    Given I have an expense tag "food"
    And I have an expense of "12.50" noted "Pizza" tagged "food" today
    When I open the Budget Expense page
    And I attach the file "receipt.pdf" to the expense "Pizza"
    Then the attachment list shows "receipt.pdf"
    When I download the attachment "receipt.pdf"
    Then the downloaded file is named "receipt.pdf" and has the size of the fixture "receipt.pdf"
