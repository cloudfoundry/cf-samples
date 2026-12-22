# Node.js sample using npm

A minimal [Express](https://expressjs.com/) application for the
[Node.js buildpack](https://docs.cloudfoundry.org/buildpacks/node/index.html).
It shows a standard npm deployment:

- dependencies declared in `package.json` and locked in `package-lock.json`
- the Node.js version selected through `engines.node`
- the start command taken from the `start` script
- the app listening on the `PORT` Cloud Foundry assigns

Its page shows the information Cloud Foundry provides to the app through
`VCAP_APPLICATION`, `CF_INSTANCE_INDEX` and `VCAP_SERVICES`.

It replaces [cloudfoundry-samples/cf-sample-app-nodejs](https://github.com/cloudfoundry-samples/cf-sample-app-nodejs).

## Deploy

```sh
cf push
```

To choose a stack, for example `cflinuxfs5`:

```sh
cf push -s cflinuxfs5
```

## Run locally

```sh
npm install
npm start
```

The app listens on `http://localhost:8080` unless `PORT` is set.

## Test

```sh
npm test
```
