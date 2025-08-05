# FriendGarden
The backend piece of the implementation

# Architecture
## File Structure
[Vertically sliced](https://www.jimmybogard.com/vertical-slice-architecture/) feature folder structure
```bash
internal/
├── account/
│   ├── user/
│   ├── profile/
├── inventory/
│   ├── product/
│   ├── stock/
```
Each feature slice decides for itself how to best implement the solution. The goal is to allow for agility and not focus on premature code optimization via code reusability.
Discovery of re-usable code will go in the `lib` folder.

# Testing
[Test Docs](https://go.dev/doc/tutorial/add-a-test)
Behavior driven testing using [godog](https://github.com/cucumber/godog?tab=readme-ov-file)
```
go test -v ./bdd
=== RUN   TestGodogExampleFeature
Feature: eat godogs
  In order to be happy
  As a hungry gopher
  I need to be able to eat godogs
=== RUN   TestGodogExampleFeature/Eat_5_out_of_12

  Scenario: Eat 5 out of 12          # features/godogs/godogs.feature:6
    Given there are 12 godogs        # godogs_test.go:63 -> thinking-of-u-go/bdd.thereAreGodogs
    When I eat 5                     # godogs_test.go:64 -> thinking-of-u-go/bdd.iEat
    Then there should be 7 remaining # godogs_test.go:65 -> thinking-of-u-go/bdd.thereShouldBeRemaining
=== RUN   TestGodogExampleFeature/Eat_12_out_of_12

  Scenario: Eat 12 out of 12            # features/godogs/godogs.feature:11
    Given there are 12 godogs           # godogs_test.go:63 -> thinking-of-u-go/bdd.thereAreGodogs
    When I eat 12                       # godogs_test.go:64 -> thinking-of-u-go/bdd.iEat
    Then there should be none remaining

Feature: do not eat godogs
  In order to be fit
  As a well-fed gopher
  I need to be able to avoid godogs
=== RUN   TestGodogExampleFeature/Eat_0_out_of_12

  Scenario: Eat 0 out of 12           # features/godogs/nodogs.feature:6
    Given there are 12 godogs         # godogs_test.go:63 -> thinking-of-u-go/bdd.thereAreGodogs
    When I eat 0                      # godogs_test.go:64 -> thinking-of-u-go/bdd.iEat
    Then there should be 12 remaining # godogs_test.go:65 -> thinking-of-u-go/bdd.thereShouldBeRemaining
=== RUN   TestGodogExampleFeature/Eat_0_out_of_0

  Scenario: Eat 0 out of 0              # features/godogs/nodogs.feature:11
    Given there are 0 godogs            # godogs_test.go:63 -> thinking-of-u-go/bdd.thereAreGodogs
    When I eat 0                        # godogs_test.go:64 -> thinking-of-u-go/bdd.iEat
    Then there should be none remaining

4 scenarios (2 passed, 2 undefined)
12 steps (10 passed, 2 undefined)
579.5µs

You can implement step definitions for undefined steps with these snippets:

func thereShouldBeNoneRemaining() error {
        return godog.ErrPending
}

func InitializeScenario(ctx *godog.ScenarioContext) {
        ctx.Step(`^there should be none remaining$`, thereShouldBeNoneRemaining)
}

--- PASS: TestGodogExampleFeature (0.00s)
    --- PASS: TestGodogExampleFeature/Eat_5_out_of_12 (0.00s)
    --- PASS: TestGodogExampleFeature/Eat_12_out_of_12 (0.00s)
    --- PASS: TestGodogExampleFeature/Eat_0_out_of_12 (0.00s)
    --- PASS: TestGodogExampleFeature/Eat_0_out_of_0 (0.00s)
=== RUN   TestPing
Feature: do not eat godogs
  In order to be fit
  As a well-fed gopher
  I need to be able to avoid godogs
=== RUN   TestPing/Latest_message_OK

  Scenario: Latest message OK      # features/ping/ping.feature:6
    Given the latest ping endpoint # ping_test.go:88 -> thinking-of-u-go/bdd.givenLatestPingEndpoint
[GIN] 2025/08/03 - 15:14:36 | 200 |         300µs |       192.0.2.1 | GET      "/ping/latest"
    When get latest ping           # ping_test.go:89 -> thinking-of-u-go/bdd.getLatestPing
    Then then status Ok            # ping_test.go:90 -> thinking-of-u-go/bdd.thenStatusOk

1 scenarios (1 passed)
3 steps (3 passed)
620.958µs
--- PASS: TestPing (0.00s)
    --- PASS: TestPing/Latest_message_OK (0.00s)
PASS
ok      thinking-of-u-go/bdd    (cached)

```


# Database
GORM with [postgres](https://gorm.io/docs/connecting_to_the_database.html#PostgreSQL) connector
```bash
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres
```

Boot the local db
```bash
docker compose up -d
```