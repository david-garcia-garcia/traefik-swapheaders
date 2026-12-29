---
title: Home
hide:
  - navigation
  - toc
---

<div class="hero" markdown>

<img class="hero__logo" src="assets/logo.svg" alt="" width="160" height="160">

<p class="hero__eyebrow">Traefik middleware plugin</p>

# Rules for your headers, in both directions

<p class="hero__lead">Traefik SwapHeaders changes request and response headers with ordered rules: set, delete, replace, copy, move or change their case. It also moves headers between the response and the request, so your applications can write to the Traefik access log without telling the client.</p>

<div class="hero__actions" markdown>
[Get started](quick-start.md){ .md-button .md-button--primary }
[See the examples](examples.md){ .md-button }
</div>

</div>

## See where the rules run

![Animated diagram. onRequest rules run before the service is called and onResponse rules before the client gets the response. The access log is written at the end.](assets/diagrams/request.svg){ data-diagram=1 }

## What you can do

<div class="grid cards components" markdown>

-   :lucide-log-in:{ .lg } **Change what the service receives**

    ---

    - Add a header, or only when it is missing.
    - Rename, join and collect headers.
    - Turn an API key into a bearer token, or read one cookie.
    - Send another host.

    <p class="component__setting">Rules in <code>onRequest</code></p>

    [:lucide-arrow-right: Request examples](examples-request.md)

-   :lucide-log-out:{ .lg } **Change what the client receives**

    ---

    - Add security headers.
    - Hide the software of your services.
    - Add attributes to every cookie.
    - Correct the address of a redirect.

    <p class="component__setting">Rules in <code>onResponse</code> on the <code>response</code></p>

    [:lucide-arrow-right: Response examples](examples-response.md)

-   :lucide-scroll-text:{ .lg } **Decide what is logged**

    ---

    - Log the user or the tenant that your application knows.
    - Hide secrets in the log, and not from the service.
    - Clients cannot forge the values.

    <p class="component__setting">Rules in <code>onResponse</code> on the <code>request</code></p>

    [:lucide-arrow-right: Access log examples](examples-logging.md)

-   :lucide-arrow-left-right:{ .lg } **Use the request in the response**

    ---

    - Return the request ID to the client.
    - Also when the service does not get it: the plugin keeps the original request.

    <p class="component__setting">Rules that <code>copy</code> from <code>originalRequest</code></p>

    [:lucide-arrow-right: Examples with both](examples-both.md)

</div>

## Where to go next

<div class="grid cards next" markdown>

-   :lucide-rocket:{ .lg } **[Quick start](quick-start.md)**

    Install the plugin and add a first middleware.

-   :lucide-list-checks:{ .lg } **[All the examples](examples.md)**

    Every one is tested in a real Traefik.

-   :lucide-waypoints:{ .lg } **[How it works](how-it-works.md)**

    When rules run, and what they can see.

-   :lucide-sliders-horizontal:{ .lg } **[Configuration](configuration.md)**

    Every option, field and error.

-   :lucide-gauge:{ .lg } **[Benchmarks](benchmarks.md)**

    What the plugin costs in Traefik.

-   :lucide-library:{ .lg } **[Traefik plugin catalog](https://david-garcia-garcia.github.io/traefik-plugin-catalog/)**

    Find other plugins, ranked by how well they are maintained.

</div>
