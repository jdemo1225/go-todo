# Rules for agents

What you would otherwise get wrong in this repo. To install and run the app, see the README's
[Installation](README.md#installation) and [Usage](README.md#usage).

## Checks

- `scripts/rover.sh gate` builds, vets and tests. It must pass before you submit a change.
- `scripts/rover.sh vet` only vets.
- Both take packages to narrow them, such as `./routes`, and `gate` also takes `-run REGEXP`.
- They need Go and nothing else: no `.env`, no variable, no database server.

## Settings

- The app needs `PORT` and `DB_PATH`, set in `.env`. A variable already set in the environment
  wins over the file.
- Never commit a `.env`, and never read one you did not make. To run the app, make one in your own
  worktree as the README says. The example's `DB_PATH` is relative, so the worktree gets its own
  database.
- A new setting goes in `.env.example` and in the README.

## Database

- It is one SQLite file, opened through `modernc.org/sqlite`. That driver is pure Go: do not swap
  it for one that needs a C compiler.
- `config.Database()` creates the tables with `CREATE TABLE IF NOT EXISTS`, and there are no
  migrations. A column added there does not reach a file that already has the table. A schema
  change must keep existing files working; test it as `TestDatabaseFromBeforeTheHistory` does.
- There is one connection, `SetMaxOpenConns(1)`. While a transaction or a result set is open, a
  query on the `*sql.DB` waits forever. Run everything inside a transaction on the transaction,
  and close a result set before the next query.
- Todo ids are never reused, so keep `AUTOINCREMENT`. `/complete/{id}` and `/delete/{id}` answer
  301, which browsers cache: with a reused id, the request would not reach the server.

## Changing a todo

A change to a todo and its history entry are saved together, or neither is. Write through
`change()` in `controllers/history.go`. Its statement changes at most one todo and ends in
`RETURNING id, item`. Without that ending the change is rolled back and no error is returned.

## Templates

`controllers.Init` parses the files in `./views` once, at startup. Parse a new template there, run
the app from the repo's root, and restart it to see an edit.

## Tests

- `routes/web_test.go` has the helpers that serve the real routes on a database file in a
  temporary folder: `useDatabase(t)`, then `start(t)`.
- Set the clock through `controllers.Now`, as `setClock` in `routes/history_test.go` does. No test
  may sleep or depend on the time of day.

## Work

- Each item has one branch and one worktree, in `.work/<item>`. Git ignores `.work/` through the
  clone's `.git/info/exclude`, not `.gitignore`. If `git status` lists it, add it there.
- The `.work/rover*` folders belong to rover, which tests and merges the work. Leave them alone.
- Do not push, and do not merge into main. Rover merges approved work into main and pushes it.
