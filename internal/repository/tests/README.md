# Repository Tests

Repository tests require a live Postgres connection. They validate that
GORM queries, pagination, and constraints work correctly against the real DB schema.

## Running

```bash
# Requires: DB running and .env.test configured (see tests/integration/README.md)
go test ./internal/repository/tests/...
```

## Pattern

Each test:
1. Opens a GORM connection to the test DB
2. Runs `AutoMigrate` to ensure the schema is current
3. Seeds data, runs the repository method, asserts the result
4. Uses `t.Cleanup` to delete seeded rows — no manual teardown

```go
func TestFindByEmail(t *testing.T) {
    db := testDB(t)
    repo := repository.NewUserRepository(db)

    user := &domain.User{Name: "Alice", Email: "alice@test.com", Password: "hashed"}
    _ = repo.Create(user)
    t.Cleanup(func() { db.Delete(user) })

    found, err := repo.FindByEmail("alice@test.com")
    if err != nil || found.ID != user.ID {
        t.Fail()
    }
}
```
