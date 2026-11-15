# COMP 4015 News

This is a Go/Gin+templ application starter kit using, PostgreSQL, Valkey, and a
PostgreSQL-backed email queue (specifically, `jobs` and `failed_jobs` tables).

## Start

Requires Docker with Linux containers, Docker Compose, and GNU Make.

```sh
make up
make migrate
```

- Go Application: [localhost:9000](http://localhost:9000)
- Mailpit: [localhost:8025](http://localhost:8025)

The app always runs under Delve to make debugging easy. In VS Code, install the recommended Go extension
and press F5 using **Attach to Go app (Docker)** (or Run > Start Debugging).

## Commands

| Command | Purpose |
| --- | --- |
| `make build` | Generate templates/CSS, build, and vet |
| `make clean` | Remove generated templ/CSS, binaries, coverage reports, and `node_modules` |
| `make format` | Format Go and templ files |
| `make test` | Run all tests with local services |
| `make coverage` | Run all tests, generate `coverage.out` and `coverage.html`, and open the HTML report |
| `make redrive JOB_ID=2` | Retry a failed job |
| `make rebuild` | Rebuild without Watch |
| `make down` | Stop containers and preserve data |

Run one worker; `make up` starts it automatically. Logs are in `logs/server.log`,
and Node dependencies are in `node_modules/`. Both are visible on the host and
shared with Docker. Dependencies install automatically; host Node is not required.

## Application guide

Some supplied tests expect `501 Not Implemented`; update these tests to assert
proper behaviour as you implement the endpoints.

Register routes in `internal/web/routes.go`. Keep request handling in
`internal/handlers`, account logic in `internal/auth`, SQL in `internal/domain`,
and views in `internal/ui`.

Retrieve the authenticated user inside a Gin handler:

```go
ctx := c.Request.Context()
user := auth.CurrentUser(ctx)
```

An empty `user.ID` means guest. Register protected routes on the `members` group;
check record ownership with `auth.IsOwner(ctx, post.UserID)` and owner-scoped SQL.
In templ components, use `auth.CurrentUser(ctx)`.

| Task | Pattern |
| --- | --- |
| Render a page | `httpkit.Render(c, page)` |
| Missing resource | `httpkit.NotFound(c)`, then return |
| Unexpected error | `httpkit.ServerError(c, err)`, then return |
| Protect a POST form | Include `@ui.CSRF()`; GET search needs no token |
| Show feedback | `session.AddFlash(ctx, sessions, flash)`, then redirect with 303 to follow the PRG pattern |
| Read feedback | `session.PopFlash(ctx, sessions)`; use `session.Success` for green messages |
| Queue email | `jobs.EnqueueEmail(ctx, tx, email)` inside the account/token transaction |

Registration creates an account without sending an email. Students implement the
verification token and email workflow; password reset provides a working example.

Create the Valkey store and listing cache at startup and inject the cache into the post handler:

```go
listingStore := cache.NewValkeyStore(valkey)
listing := posts.NewListingCache(postRepository, listingStore, time.Minute)
postHandler := handlers.NewPostsHandler(handlers.PostsHandlerDependencies{
    Posts:    postRepository,
    Listing:  listing,
    Sessions: sessions,
})
```
