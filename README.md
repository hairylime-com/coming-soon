# Coming Soon

Private, reusable Hairylime Cloud placeholder web application. Go 1.22+, standard library only. No database or storage required.

## Cloud2

Create a web application using repository `hairylime-com/coming-soon`, branch `main`, source directory `.`, Native Go build, port 8080, 128 MiB memory and minimum supported CPU. Supply a repository-scoped read-only GitHub token. Disable automatic deployment if desired.

Set `APP_NAME=Vitsmida` and `APP_MESSAGE=We're preparing something new.` (or another product name and message). `PORT` is supplied by Cloud2, defaulting to 8080 locally. `/healthz` returns HTTP 200; `/` serves the placeholder. No external dependencies.

## Local verification

```sh
go test ./...
go build ./...
APP_NAME=Vitsmida go run .
```

Visit http://localhost:8080/ and http://localhost:8080/healthz. Replace the deployment source when the real product is ready, subject to Cloud2 configuration support.
