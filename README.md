# requirements:
you'll need Postgres and Go installed to run the program.
example with brew (macOS)
```
brew install postgresql@15
```
# installation:
install the gator CLI using go install:
```
go install github.com/marcodellav/gator@latest
```
# database setup:
set up the config file and database schema, then run the program. 
```
goose -dir sql/schema  postgres 'postgres://<username>:@localhost:5432/gator' up
```
# commands:

create a user:
```
gator register marco
New user created:  marco
```
login as user <user>:
```
gator login marco
user marco has been set
```
add a feed:
```
gator addfeed "Hacker News RSS" "https://hnrss.org/newest"
* Name:        Hacker News RSS
* ID:          ecb0a131-176f-4a92-bebf-d9dd1e12b8f4
* URL:         https://hnrss.org/newest
* Created:     2026-12-29 20:27:48.691158 +0000 +0000
* Updated:     2026-12-29 20:27:48.691158 +0000 +0000
* User:        marco
```
