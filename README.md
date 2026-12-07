Hostinger module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with [Hostinger](https://www.hostinger.com/).
It makes use of [libdns/hostinger](https://github.com/libdns/hostinger)

## Caddy module name

```
dns.providers.hostinger
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "hostinger",
				"api_token": "YOUR_API_TOKEN"
			}
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns hostinger <api_token>
}
```

```
# one site
tls {
	dns hostinger <api_token>
}
```

or alternatively:


```
tls {
    dns hostinger {
        api_token 		<api token>
        user_agent      <custom user agent>
        debug_level 	<debug level for client 0, 1, 2 or 3>
    }
}
```
