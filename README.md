zone_ee module for Caddy
========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with [Zone.ee](https://www.zone.ee/).

## Caddy module name

```
dns.providers.zone_ee
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "zone_ee",
				"username": "YOUR_ZONE_EE_USERNAME",
				"api_key": "YOUR_ZONE_EE_API_KEY"
			}
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns zone_ee {
		username YOUR_ZONE_EE_USERNAME
		api_key  YOUR_ZONE_EE_API_KEY
	}
}
```

```
# one site
tls {
	dns zone_ee {
		username YOUR_ZONE_EE_USERNAME
		api_key  YOUR_ZONE_EE_API_KEY
	}
}
```
