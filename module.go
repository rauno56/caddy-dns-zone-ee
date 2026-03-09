package zoneee

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
)

func init() {
	caddy.RegisterModule(Module{})
}

// Module wraps Provider as a Caddy module for use with the Caddy DNS challenge.
type Module struct {
	Provider
}

// CaddyModule returns the Caddy module information.
func (Module) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.zone_ee",
		New: func() caddy.Module { return new(Module) },
	}
}

// UnmarshalCaddyfile parses the Caddyfile configuration for the Zone.ee DNS provider.
//
// Syntax:
//
//	zone_ee {
//	    username <username>
//	    api_key  <api_key>
//	}
func (m *Module) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "username":
				if !d.NextArg() {
					return d.ArgErr()
				}
				m.Username = d.Val()
			case "api_key":
				if !d.NextArg() {
					return d.ArgErr()
				}
				m.APIKey = d.Val()
			default:
				return d.Errf("unrecognized directive: %s", d.Val())
			}
		}
	}
	return nil
}

// Compile-time interface check.
var _ caddyfile.Unmarshaler = (*Module)(nil)
