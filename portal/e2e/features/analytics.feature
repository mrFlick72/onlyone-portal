@analytics
Feature: Analytics
  Background:
    Given I have the expense tags "food" and "car"

  Scenario: Totals by tag for a month
    Given I spent 10.00 on "food" and 5.00 on "car" in March of this year
    When I open Analytics for March of this year
    Then the total for "food" is 10.00
    And the total for "car" is 5.00

  Scenario: Totals by year over a range
    Given I spent 7.00 on "food" in January of last year
    And I spent 3.00 on "food" in January of this year
    When I open the yearly totals from last year to this year
    Then the total for last year is 7.00
    And the total for this year is 3.00

  Scenario: Deleting an expense updates the totals
    Given I spent 10.00 on "food" and 5.00 on "car" in March of this year
    When I delete the 5.00 "car" expense
    And I open Analytics for March of this year
    Then the total for "car" is 0.00 or absent while "food" is 10.00
