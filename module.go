package hostinger

import (
	"strconv"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/hostinger"
	clientutils "github.com/pbergman/http-client-utils"
	"go.uber.org/zap"
)

// Provider lets Caddy read and manipulate DNS records hosted by this DNS provider.
type Provider struct{ *hostinger.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.hostinger",
		New: func() caddy.Module { return &Provider{new(hostinger.Provider)} },
	}
}

func (p *Provider) Provision(ctx caddy.Context) error {
	repl := caddy.NewReplacer()

	p.Provider.ApiToken = repl.ReplaceAll(p.Provider.ApiToken, "")

	if p.Provider.DebugLevel > 0 {
		p.Provider.DebugOut = zap.NewStdLog(ctx.Logger()).Writer()
	}

	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//		providername [<api_token>] {
//	      	api_token 			<api token>
//	      	user_agent 			<custom useragent>
//	      	debug_level 		<debug level for client 0, 1, 2 or 3>
//			retry_codes			<http status codes on which we should do a retry>
//			max_attempts		<max reties before failing>
//			user_agent			<custom user agent>
//		}
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {

		if d.NextArg() {
			p.Provider.ApiToken = d.Val()
		}

		if d.NextArg() {
			return d.ArgErr()
		}

		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "api_token":

				if p.Provider.ApiToken != "" {
					return d.Err("Account Name already set")
				}

				if d.NextArg() {
					p.Provider.ApiToken = d.Val()
				}

				if d.NextArg() {
					return d.ArgErr()
				}

			case "max_attempts":

				if d.NextArg() {

					val, err := strconv.Atoi(d.Val())

					if err != nil {
						return d.Errf("failed to parse max attempts: %v", err)
					}

					p.Provider.MaxAttempts = val
				}

				if d.NextArg() {
					return d.ArgErr()
				}

			case "retry_codes":

				p.Provider.RetryCodes = make([]int, 0)

				for d.NextArg() {
					val, err := strconv.Atoi(d.Val())

					if err != nil {
						return d.Errf("failed to parse max attempts: %v", err)
					}

					p.Provider.RetryCodes = append(p.Provider.RetryCodes, val)
				}

			case "user_agent":

				if d.NextArg() {
					p.Provider.UserAgent = d.Val()
				}

				if d.NextArg() {
					return d.ArgErr()
				}

			case "debug_level":

				if d.NextArg() {

					if val, err := strconv.Atoi(d.Val()); err == nil && (val > 0 && val < 4) {
						p.Provider.DebugLevel = clientutils.OutputLevel(val)
					}
				}

				if d.NextArg() {
					return d.ArgErr()
				}

			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if p.Provider.ApiToken == "" {
		return d.Err("Missing account api token")
	}

	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
