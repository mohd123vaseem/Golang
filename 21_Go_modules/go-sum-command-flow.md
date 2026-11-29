# Command-by-Command Guide: How `go.sum` Works

Here are the exact command-by-command steps showing how `go.sum` gets created, checked against Go's checksum database (`sum.golang.org`), and used to verify your code.

---

## 1. Initialize a Go module

Create a project folder and run:

```bash
go mod init example.com/demo
```

This creates `go.mod`. There is **no `go.sum` yet** because no external dependencies have been downloaded.

---

## 2. Download a package and verify with `sum.golang.org`

Import a package (for example [github.com/gorilla/mux](https://github.com/gorilla/mux)) in a `.go` file or run:

```bash
go get github.com/gorilla/mux@v1.8.0
```

**What happens behind the scenes:**

# Go downloads the module (usually via the Go module proxy, proxy.golang.org, by default) into your local module cache (GOMODCACHE).

# Go calculates a hash (h1:...) from the files it downloaded.

# Unless disabled (for example, via GOPRIVATE or GONOSUMDB), Go queries sum.golang.org for the signed checksum of that module version.

# Go compares the two hashes:

   Match: Go records the checksum in go.sum (if not already present) and lets you proceed.

   Mismatch: Go rejects it and fails the command instead of silently accepting altered files.

---

## 3. Inspect what got recorded in `go.sum`

Open `go.sum` and check its contents (or view it in the terminal):

```bash
cat go.sum
```

You will typically see **two lines per module version**—one for the module's own `go.mod` file and one for the module archive contents (`h1:...`). Commit **both** `go.mod` and `go.sum` to Git.

# First hash (<module> <version> h1:...): Hashes the code/files of that external library at that version.

# Second hash (<module> <version>/go.mod h1:...): Hashes that external library's own go.mod file (which lists the dependencies that external library needs)—not your project's go.mod file.

---

## 4. Verify cached modules against `go.sum`

Run:

```bash
go mod verify
```

Go re-hashes the downloaded module files in your local cache and compares them against the checksums recorded in `go.sum`:

- If everything matches, it prints `all modules verified`.
- If a cached file was modified or corrupted, `go mod verify` fails and tells you which module failed verification.

---

## 5. Clean up unused entries when code changes

If you delete an import or switch library versions in your code, run:

```bash
go mod tidy
```

This updates `go.mod` and trims unneeded checksum lines from `go.sum` so your checksum file stays in sync with your actual dependency graph.

---

## 6. Build or test with checksum enforcement

Run a normal build or test:

```bash
go build ./...
```

Whenever Go fetches a module or resolves dependencies, it checks against `go.sum` (and `sum.golang.org` for new entries). If a checksum ever mismatches, Go aborts the build instead of compiling altered code.
