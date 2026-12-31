# Java sample using Spring Boot

A minimal [Spring Boot](https://spring.io/projects/spring-boot) application for the
[Java buildpack](https://docs.cloudfoundry.org/buildpacks/java/index.html).
It shows how to deploy an executable JAR:

- the JAR built with [Maven](https://maven.apache.org/) before the push; the
  Java buildpack doesn't compile source code
- `path` in `manifest.yml` pointing to that JAR
- the app listening on the `PORT` Cloud Foundry assigns, set in
  `application.properties`

Its page shows the information Cloud Foundry provides to the app through
`VCAP_APPLICATION`, `CF_INSTANCE_INDEX` and `VCAP_SERVICES`.

It replaces [cloudfoundry-samples/cf-sample-app-spring](https://github.com/cloudfoundry-samples/cf-sample-app-spring).

## Deploy

You need Maven and JDK 17 or later.

```sh
mvn package
cf push
```

To choose a stack, for example `cflinuxfs5`:

```sh
cf push -s cflinuxfs5
```

### Java version

The app is compiled for Java 17, the buildpack's default. To run it on another
version, set `JBP_CONFIG_OPEN_JDK_JRE`, for example in `manifest.yml`:

```yaml
    env:
      JBP_CONFIG_OPEN_JDK_JRE: '{ jre: { version: 21.+ } }'
```

## Run locally

```sh
mvn spring-boot:run
```

The app listens on `http://localhost:8080` unless `PORT` is set.

## Test

```sh
mvn test
```
