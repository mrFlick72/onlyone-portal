@utility
Feature: Utility
  Scenario: Merging PDFs keeps the order chosen in the list
    When I open the PDF Joiner page
    And I add the PDF "first-page.pdf"
    And I add the PDF "second-page.pdf"
    And I move the PDF "first-page.pdf" down
    Then the PDF list is "second-page.pdf, first-page.pdf"
    When I choose the compression "Smallest — screen (72 dpi)"
    And I merge the PDFs
    Then the PDFs were merged with the compression level "screen"
    And the downloaded PDF is named "merged.pdf" and reads "second first"

  Scenario: A file that is not really a PDF is rejected
    When I open the PDF Joiner page
    And I add the PDF "postscript-renamed.pdf"
    And I merge the PDFs
    Then the PDF Joiner shows the error "\"postscript-renamed.pdf\" is not a PDF"
