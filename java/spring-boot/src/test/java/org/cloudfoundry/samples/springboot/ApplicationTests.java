package org.cloudfoundry.samples.springboot;

import static org.assertj.core.api.Assertions.assertThat;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.http.HttpResponse.BodyHandlers;

import org.junit.jupiter.api.Nested;
import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.context.SpringBootTest.WebEnvironment;
import org.springframework.boot.test.web.server.LocalServerPort;

class ApplicationTests {

    static HttpResponse<String> get(int port) throws Exception {
        HttpRequest request = HttpRequest.newBuilder(URI.create("http://localhost:" + port + "/")).build();
        return HttpClient.newHttpClient().send(request, BodyHandlers.ofString());
    }

    @Nested
    @SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT, properties = {
            """
            VCAP_APPLICATION={"application_name":"<my-app>",\
            "application_uris":["a.example.com","b.example.com"],\
            "space_name":"dev","limits":{"mem":768,"disk":1024}}""",
            """
            VCAP_SERVICES={"p-mysql":[{"label":"p-mysql","name":"My_db 1.0","plan":"small",\
            "credentials":{"password":"secret"}}]}""",
            "CF_INSTANCE_INDEX=3" })
    class OnCloudFoundry {

        @LocalServerPort
        int port;

        @Test
        void showsAppAndServiceInformation() throws Exception {
            HttpResponse<String> response = get(port);

            assertThat(response.statusCode()).isEqualTo(200);
            assertThat(response.headers().firstValue("content-type")).hasValueSatisfying(
                    type -> assertThat(type).isEqualToIgnoringCase("text/html;charset=UTF-8"));
            assertThat(response.body())
                    .contains("Hello from Spring Boot on Cloud Foundry")
                    .contains("Grüße · こんにちは · 👋")
                    .contains("<th>App name</th><td>&lt;my-app&gt;</td>")
                    .contains("<th>App URIs</th><td>a.example.com, b.example.com</td>")
                    .contains("<th>Space</th><td>dev</td>")
                    .contains("<th>Instance index</th><td>3</td>")
                    .contains("<th>Memory limit</th><td>768M</td>")
                    .contains("<th>Disk limit</th><td>1024M</td>")
                    .contains("<th>Service</th><td>p-mysql</td>")
                    .contains("<th>Service name</th><td>My_db 1.0</td>")
                    .contains("<th>Service plan</th><td>small</td>")
                    .doesNotContain("secret");
        }
    }

    @Nested
    @SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
    class OutsideCloudFoundry {

        @LocalServerPort
        int port;

        @Test
        void showsPlaceholders() throws Exception {
            assertThat(get(port).body())
                    .contains("<th>App name</th><td>-</td>")
                    .contains("<th>App URIs</th><td>-</td>")
                    .contains("<th>Memory limit</th><td>-</td>")
                    .contains("No services are bound to this app.");
        }
    }
}
