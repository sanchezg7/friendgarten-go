Feature: Pinging Friends
  We have to allow pings to be sent and received

  Scenario: Getting Latest message OK
    Given the latest ping endpoint
    When get latest ping
    Then then status Ok

  Scenario: Scheduling a ping to be sent
    Given a crafted ping
    When schedule ping
    Then ping schedule record is created

  Scenario: Processing a scheduled ping
    Given a scheduled ping
    When process ping
    Then ping process time recorded


