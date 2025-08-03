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
Behavior driven testing using [godog](https://github.com/cucumber/godog?tab=readme-ov-file)
```
go test -v ./bdd
```

We use [Resty](https://github.com/go-resty/resty?tab=readme-ov-file) as a client to make calls

# Database
GORM
```bash
go get -u gorm.io/gorm
```