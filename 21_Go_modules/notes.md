# Go Modules (`go mod`) and `go.sum` — Step-by-Step Notes

## 1. What Are Go Modules (`go mod`)?

When building backend services in Go, you usually pull in third-party libraries (such as routers, database drivers, or utilities) rather than writing everything from scratch. **Go modules** is Go's built-in dependency management system that tracks:

- Your project's module path/identity (often a repository URL)
- The Go language version your project targets
- The external packages and versions your code depends on

### Why We Need Go Modules

- **Reproducible builds:** Every developer machine, CI runner, and production server gets the same library versions so code does not break unexpectedly due to unpinned upstream changes.
- **Cleaner project setup than legacy `GOPATH`:** Modules remove the friction of managing older `GOPATH` workspace conventions when working across multiple projects and versions.

---

## 2. How Reproducible Builds Work in Go

1. **Exact Version Pinning in `go.mod`:** Dependencies are recorded with explicit versions (for example, `v1.8.0`) in `go.mod`. Normal builds do not silently jump to newer versions unless you explicitly update them.
2. **Minimal Version Selection (MVS):** When multiple packages constrain a shared dependency, Go deterministically selects the lowest version that satisfies all `go.mod` requirements.
3. **Integrity Locking via `go.sum`:** `go.sum` records cryptographic checksums (`h1:...`) for module versions so Go can verify that the files match expected hashes.
4. **Module Cache vs. `vendor`:**
   - **Module cache (`GOMODCACHE`):** Stores downloaded modules centrally on your machine for reuse across builds.
   - **Vendoring (`go mod vendor` + `-mod=vendor`):** Copies required dependencies into a local `vendor/` folder, useful for offline, air-gapped, or tightly restricted build environments.

Always commit **both** `go.mod` and `go.sum` to version control.

---

## 3. How `go.sum` Works (Plain-English Walkthrough)

Think of a library as a bundle of files and a **checksum** (hash) as its unique digital fingerprint. Changing even a single character changes the fingerprint.

1. **Local hash calculation:** Go downloads a module version into your local module cache and calculates a checksum from the downloaded files.
2. **Official verification via `sum.golang.org`:** For public modules, Go checks against the signed, append-only **Go Checksum Database** (`sum.golang.org`) operated for the Go ecosystem.
3. **Recording in `go.sum`:** When verified, Go writes the checksum lines into `go.sum`. You will typically see **two lines per module version**:
   - One for the module's own `.mod` file
   - One for the module archive contents (`h1:...`)
4. **Ongoing verification:** Future builds and `go mod verify` re-check hashes against `go.sum` (and `sum.golang.org` for new entries). If a checksum mismatches, Go fails loudly instead of compiling altered or corrupted code.

*(For private repositories, configure `GOPRIVATE` / `GONOSUMDB` so private module names are not queried against the public checksum database.)*

---

## 4. Command-by-Command Steps for `go.sum`

### Step 1: Initialize a Go module
```bash
go mod init [example.com/demo](https://example.com/demo)