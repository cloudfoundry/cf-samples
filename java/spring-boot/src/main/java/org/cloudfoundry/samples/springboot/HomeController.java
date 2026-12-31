package org.cloudfoundry.samples.springboot;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.util.HtmlUtils;

@RestController
class HomeController {

    private static final String PAGE = """
            <!DOCTYPE html>
            <html lang="en">
            <head>
              <meta charset="utf-8">
              <meta name="viewport" content="width=device-width, initial-scale=1">
              <title>Spring Boot on Cloud Foundry</title>
              <style>
                body { font-family: sans-serif; max-width: 40rem; margin: 2rem auto; padding: 0 1rem; }
                th { text-align: left; padding-right: 1rem; }
              </style>
            </head>
            <body>
              <h1>Hello from Spring Boot on Cloud Foundry</h1>
              <p>Grüße · こんにちは · 👋</p>
              <table>
            {{rows}}  </table>
            </body>
            </html>
            """;

    private final CfEnvironment cf;

    HomeController(CfEnvironment cf) {
        this.cf = cf;
    }

    @GetMapping(path = "/", produces = "text/html;charset=UTF-8")
    String home() {
        String rows = row("Buildpack", "Java")
                + row("App name", cf.application("application_name"))
                + row("App URIs", cf.uris())
                + row("Space", cf.application("space_name"))
                + row("Instance index", cf.instanceIndex())
                + row("Memory limit", megabytes(cf.application("limits.mem")))
                + row("Disk limit", megabytes(cf.application("limits.disk")))
                + row("Java version", System.getProperty("java.version"))
                + cf.firstService()
                        .map(service -> row("Service", service.label())
                                + row("Service name", service.name())
                                + row("Service plan", service.plan()))
                        .orElseGet(() -> row("Services", "No services are bound to this app."));
        return PAGE.replace("{{rows}}", rows);
    }

    private static String megabytes(String value) {
        return value == null ? null : value + "M";
    }

    private static String row(String label, String value) {
        String text = value == null || value.isEmpty() ? "-" : HtmlUtils.htmlEscape(value, "UTF-8");
        return "    <tr><th>" + label + "</th><td>" + text + "</td></tr>\n";
    }
}
