Feature: do not eat godogs
  In order to be fit
  As a well-fed gopher
  I need to be able to avoid godogs

  Scenario: Latest message OK
    Given the latest ping endpoint
    When get latest ping
    Then then status Ok
