package org.cloudfoundry.samples.springboot;

import java.util.List;
import java.util.Optional;

import org.springframework.boot.context.properties.bind.Bindable;
import org.springframework.boot.context.properties.bind.Binder;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Component;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * Reads the application and service information Cloud Foundry provides.
 * On Cloud Foundry, Spring Boot makes the content of VCAP_APPLICATION available
 * as vcap.application.* properties. It does the same for VCAP_SERVICES, but those
 * property names contain the service name; to list services with any name, this
 * class reads the JSON instead.
 */
@Component
class CfEnvironment {

    record Service(String label, String name, String plan) {
    }

    private final Environment environment;
    private final JsonMapper json;

    CfEnvironment(Environment environment, JsonMapper json) {
        this.environment = environment;
        this.json = json;
    }

    /** A value of VCAP_APPLICATION, e.g. "space_name" or "limits.mem", or null. */
    String application(String key) {
        return environment.getProperty("vcap.application." + key);
    }

    /** The app's routes, or null if it has none. */
    String uris() {
        List<String> uris = Binder.get(environment)
                .bind("vcap.application.application-uris", Bindable.listOf(String.class))
                .orElse(List.of());
        return uris.isEmpty() ? null : String.join(", ", uris);
    }

    String instanceIndex() {
        return environment.getProperty("CF_INSTANCE_INDEX");
    }

    Optional<Service> firstService() {
        JsonNode services = json.readTree(environment.getProperty("VCAP_SERVICES", "{}"));
        return services.valueStream()
                .flatMap(JsonNode::valueStream)
                .findFirst()
                .map(service -> new Service(text(service, "label"), text(service, "name"), text(service, "plan")));
    }

    private static String text(JsonNode service, String field) {
        return service.path(field).asString(null);
    }
}
