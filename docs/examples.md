[Documentation](README.md) › Examples

# Examples

Find what you want to do, and copy the rules. Each example has the configuration and a table with what the client, the service and the access log see.

> [!TIP]
> Every example is tested. The integration tests load them from these pages into a real Traefik and check each row of the tables.

You can combine them: put the rules of several examples in the same lists, in the order you need.

## [Change what the service receives](examples-request.md)

| | Rules |
| --- | --- |
| [Add a header](examples-request.md#add-a-header) | `set` |
| [Add a header only when it is missing](examples-request.md#add-a-header-only-when-it-is-missing) | `set` |
| [Use the first header that exists](examples-request.md#use-the-first-header-that-exists) | `delete`, `copy` |
| [Add another value](examples-request.md#add-another-value) | `set` |
| [Join a value to the existing one](examples-request.md#join-a-value-to-the-existing-one) | `set` |
| [Add a header only in some requests](examples-request.md#add-a-header-only-in-some-requests) | `delete`, `set` |
| [Delete a header](examples-request.md#delete-a-header) | `delete` |
| [Delete several headers](examples-request.md#delete-several-headers) | `delete` |
| [Keep only the headers you know](examples-request.md#keep-only-the-headers-you-know) | `delete`, `copy` |
| [Remove part of a value](examples-request.md#remove-part-of-a-value) | `replace` |
| [Rewrite a value with groups](examples-request.md#rewrite-a-value-with-groups) | `replace` |
| [Change the same text in several headers](examples-request.md#change-the-same-text-in-several-headers) | `replace` |
| [Change to lower or upper case](examples-request.md#change-to-lower-or-upper-case) | `case` |
| [Rename a header](examples-request.md#rename-a-header) | `move` |
| [Rename a header unless the new one exists](examples-request.md#rename-a-header-unless-the-new-one-exists) | `move` |
| [Copy a header to another name](examples-request.md#copy-a-header-to-another-name) | `copy` |
| [Join two headers into one](examples-request.md#join-two-headers-into-one) | `move` |
| [Collect headers into one](examples-request.md#collect-headers-into-one) | `move` |
| [Turn an API key into a bearer token](examples-request.md#turn-an-api-key-into-a-bearer-token) | `replace`, `move` |
| [Read one cookie](examples-request.md#read-one-cookie) | `copy`, `replace` |
| [Send another host](examples-request.md#send-another-host) | `set` |
| [Change part of the host](examples-request.md#change-part-of-the-host) | `replace` |
| [Write the host in lower case](examples-request.md#write-the-host-in-lower-case) | `case` |
| [Take the host from a header, and keep the original](examples-request.md#take-the-host-from-a-header-and-keep-the-original) | `copy`, `move` |
| [Send the address of the service](examples-request.md#send-the-address-of-the-service) | `delete` |

## [Change what the client receives](examples-response.md)

| | Rules |
| --- | --- |
| [Add security headers](examples-response.md#add-security-headers) | `set` |
| [Overwrite a header of the service](examples-response.md#overwrite-a-header-of-the-service) | `set` |
| [Add a header only when the service sends none](examples-response.md#add-a-header-only-when-the-service-sends-none) | `set` |
| [Add another cookie](examples-response.md#add-another-cookie) | `set` |
| [Join a value to a list](examples-response.md#join-a-value-to-a-list) | `set` |
| [Do not cache errors](examples-response.md#do-not-cache-errors) | `set` |
| [Add a header only to HTML pages](examples-response.md#add-a-header-only-to-html-pages) | `set` |
| [Use several conditions](examples-response.md#use-several-conditions) | `set` |
| [Send a header only to who asks for it](examples-response.md#send-a-header-only-to-who-asks-for-it) | `delete` |
| [Hide the software of the service](examples-response.md#hide-the-software-of-the-service) | `delete` |
| [Hide one header](examples-response.md#hide-one-header) | `delete` |
| [Add attributes to the cookies](examples-response.md#add-attributes-to-the-cookies) | `replace` |
| [Correct the address of a redirect](examples-response.md#correct-the-address-of-a-redirect) | `replace` |
| [Hide secrets inside several headers](examples-response.md#hide-secrets-inside-several-headers) | `replace` |
| [Change to lower or upper case](examples-response.md#change-to-lower-or-upper-case) | `case` |
| [Rename a header](examples-response.md#rename-a-header) | `move` |
| [Keep an old name for old clients](examples-response.md#keep-an-old-name-for-old-clients) | `copy` |
| [Collect headers into one](examples-response.md#collect-headers-into-one) | `move` |

## [Decide what the access log records](examples-logging.md)

| | Rules |
| --- | --- |
| [Log a response header and hide it from the client](examples-logging.md#log-a-response-header-and-hide-it-from-the-client) | `delete`, `move` |
| [Log a response header that the client also gets](examples-logging.md#log-a-response-header-that-the-client-also-gets) | `delete`, `copy` |
| [Log a response header with another name](examples-logging.md#log-a-response-header-with-another-name) | `delete`, `copy` |
| [Log several headers in one field](examples-logging.md#log-several-headers-in-one-field) | `delete`, `move` |
| [Log a response header only when there is an error](examples-logging.md#log-a-response-header-only-when-there-is-an-error) | `copy`, `delete` |
| [Add a mark to the log](examples-logging.md#add-a-mark-to-the-log) | `set` |
| [Hide secrets in the log](examples-logging.md#hide-secrets-in-the-log) | `replace` |
| [Leave headers out of the log](examples-logging.md#leave-headers-out-of-the-log) | `delete` |
| [Write the logged values in the same way](examples-logging.md#write-the-logged-values-in-the-same-way) | `case` |
| [Use other names in the log](examples-logging.md#use-other-names-in-the-log) | `move`, `copy` |
| [Log what the client really sent](examples-logging.md#log-what-the-client-really-sent) | `set`, `copy` |

## [Use the request in the response](examples-both.md)

| | Rules |
| --- | --- |
| [Return the request ID](examples-both.md#return-the-request-id) | `copy` |
| [Return a header that the service does not get](examples-both.md#return-a-header-that-the-service-does-not-get) | `delete`, `copy` |
| [Return what the service received](examples-both.md#return-what-the-service-received) | `case`, `copy` |
| [Return several headers](examples-both.md#return-several-headers) | `copy` |
| [Return a header and leave it out of the log](examples-both.md#return-a-header-and-leave-it-out-of-the-log) | `move` |
| [Return the host](examples-both.md#return-the-host) | `copy` |

## [Combine middlewares and write the rules in other formats](examples-setup.md)

| | Rules |
| --- | --- |
| [Use the headers of an authentication service](examples-setup.md#use-the-headers-of-an-authentication-service) | `move`, `copy` |
| [Change the response headers of another middleware](examples-setup.md#change-the-response-headers-of-another-middleware) | `delete` |
| [Share rules between routers](examples-setup.md#share-rules-between-routers) | `set` |
| [YAML file](examples-setup.md#yaml-file) | `replace`, `set`, `delete` |
| [Docker labels](examples-setup.md#docker-labels) | `replace`, `set`, `delete` |
| [TOML file](examples-setup.md#toml-file) | `replace`, `set`, `delete` |
| [See what the rules do](examples-setup.md#see-what-the-rules-do) | `delete` |
