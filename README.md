# gjk-epa

gjk-epa is a convex-polygon clearance checker. It is delivered as a headless
HTTP service and a small CLI; it serves no web frontend.

Given two convex part outlines it runs GJK to decide separation versus
penetration, then reports the closest-point distance and contact normal, or
switches to EPA for the minimum penetration depth and push-out direction.

This is geometric clearance checking for assembly gaps. It is not a physics
engine or a contact simulator. Separated pairs must keep the support point on
the Minkowski-difference hull; translating one body along the contact normal
by d must raise the reported distance by about d; translating both bodies
together must leave the gap unchanged. When the bodies overlap, EPA depth must
match the known overlap and pushing along the MTV must not leave them
penetrating.

## HTTP API

```
go run . serve -addr :8080
```

`POST /api/query` solves one pair:

```
{
  "name": "clearance-rect",
  "body_a": { "vertices": [[-1,-1],[1,-1],[1,1],[-1,1]] },
  "body_b": { "vertices": [[3,-1],[5,-1],[5,1],[3,1]] }
}
```

The bundled example has edge-to-edge clearance 2 along +x.

`POST /api/rules` runs the three cross-checks (separation translate, global
invariance, known-overlap depth).

`GET /api/health` returns `{"status":"ok"}`.

Non-convex, degenerate, or out-of-iteration inputs return HTTP 422.

## CLI

```
go run . query example/clearance-rect.json
go run . rules example/clearance-rect.json
```

Vertices must be counterclockwise, at least 3, non-zero area, and convex.
Illegal input writes to stderr and exits non-zero.

| subcommand | meaning |
|------------|---------|
| `query <file.json>` | solve one pair |
| `rules <file.json>` | run the three cross-checks |
| `serve [-addr :8080]` | start the HTTP API |
| `list` | list built-in cases |
| `version` / `help` | version / help |

## Build and test

```
go build ./...
go test ./...
```

Module targets Go 1.21.

## License

See LICENSE.
