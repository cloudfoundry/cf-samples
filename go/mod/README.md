# Go sample using Go modules

A small web app for the
[Go buildpack](https://docs.cloudfoundry.org/buildpacks/go/index.html), using
only the Go standard library. It shows a Go modules deployment:

- the app declared as a module in `go.mod`, which the buildpack builds with
  `go install`
- the start command in `Procfile`
- the app listening on the `PORT` Cloud Foundry assigns, or on several ports

Its page shows the information Cloud Foundry provides to the app through
`VCAP_APPLICATION`, `CF_INSTANCE_INDEX` and `VCAP_SERVICES`, and the instance's
uptime.

It replaces [cloudfoundry-samples/test-app](https://github.com/cloudfoundry-samples/test-app),
without its Docker image.

## Endpoints

- `/`: the page described above
- `/index`: the instance index
- `/port`: the port that received the request
- `/env`: the environment variables, with `VCAP_SERVICES` redacted because it
  holds the credentials of bound services
- `/exit`: stops the instance with exit status 1, so Cloud Foundry restarts it

## Deploy

```sh
cf push
```

To choose a stack, for example `cflinuxfs5`:

```sh
cf push -s cflinuxfs5
```

### Go version

The buildpack builds with its default Go version; the `go` line in `go.mod`
is only the minimum the code needs. To choose a version, set `GOVERSION`, for
example in `manifest.yml`:

```yaml
    env:
      GOVERSION: go1.27
```

### Several ports

The app listens on every port given with `-ports`:

```sh
cf push -c "cf-sample-go-mod -ports=8080,9090"
```

Cloud Foundry only routes to a port that is mapped to a route; see
[Configuring apps to listen on custom ports](https://docs.cloudfoundry.org/devguide/custom-ports.html).

## Run locally

```sh
go run .
```

The app listens on `http://localhost:8080` unless `PORT` or `-ports` is set.

## Test

```sh
go test ./...
```
