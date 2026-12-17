# tjanitor-cli

`tjanitor` removes stale child directories below a root path after a TTL. It is a small Go standard-library command for cleaning disposable temp trees, build caches, or test scratch space without a daemon.

The scanner looks one level below the root. It ignores regular files and symlinks, rejects the filesystem root, and requires a positive TTL. Use `--dry-run` to print candidates before deleting anything.

```sh
go run . /tmp --ttl 24h --dry-run
```

Sample output:

```text
would remove  2025-02-28T10:00:00Z  /tmp/build-1739
would remove 1 directory
```

Run the tests with:

```sh
go test ./...
```
