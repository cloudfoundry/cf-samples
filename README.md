# Cloud Foundry samples

Small sample applications for the Cloud Foundry buildpacks. Each sample shows
one deployment capability and is tested on Cloud Foundry, with the latest
buildpack release, on every supported stack.

This repository implements
[RFC 0069: Sample Application Migration and Portfolio Consolidation](https://github.com/cloudfoundry/community/blob/main/toc/rfc/rfc-0069-sample-app-migration.md).
The samples are owned by the Cloud Foundry Tutorials area of the Docs working group.

## Samples

### Go

- [mod](go/mod)

### Java

- [spring-boot](java/spring-boot)

### Node.js

- [npm](nodejs/npm)

## Layout

There is one folder per buildpack and one sub-folder per sample, for example
`nodejs/npm`. Each sample contains:

- a `manifest.yml` that `cf push` can use without changes, after the build step
  in the sample's README if it has one
- a `README.md` describing what it shows and how to deploy it
- tests that run without Cloud Foundry, where the language allows it

## Testing

The workflow for each buildpack in `.github/workflows` runs the sample's own
tests and then, on [kind-deployment](https://github.com/cloudfoundry/kind-deployment),
pushes the sample on each stack with the latest published buildpack release.
[`scripts/cf-push-smoke.sh`](scripts/cf-push-smoke.sh) does the push and checks
the stack, buildpack version and response.

To run the Cloud Foundry check yourself against any targeted space:

```sh
scripts/cf-push-smoke.sh nodejs/npm cflinuxfs4 "Hello from Node.js"
```

## Adding a sample

1. Add the sample in its own sub-folder of the buildpack's folder.
1. Add it to the matrix of that buildpack's workflow, or add a workflow for a
   new buildpack.
1. Make sure Renovate covers its dependencies in `.github/renovate.json`.
1. List it in this README.

The working group that adds a sample keeps it up to date.
