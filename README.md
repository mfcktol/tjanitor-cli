# tjanitor-cli

`tjanitor` removes stale child directories below a root path after a TTL. It is a small Go standard-library command for cleaning disposable temp trees.

The scanner looks one level below the root. Use `--dry-run` to print candidates before deleting anything.

```sh
go run . /tmp --ttl 24h --dry-run
```

Run the tests with:

```sh
go test ./...
```
