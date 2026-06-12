// Package shared exposes global CLI state (loaded config, org, service URLs)
// to domain command packages without creating import cycles.
package shared

import (
	"github.com/jasongtaylor/studio-cli/internal/config"
)

// State is set by the root command's PersistentPreRunE before any subcommand runs.
var State struct {
	Cfg   config.Config
	OrgID string
	OrgName string
}

// Cfg returns the loaded config.
func Cfg() config.Config { return State.Cfg }

// Org returns the effective organization key.
func Org() string {
	return config.ResolveOrganization(State.OrgID, State.OrgName, State.Cfg)
}

// ServiceURL returns the base URL for service (e.g. "videos").
func ServiceURL(service string) string {
	return config.ServiceURL(service, State.Cfg)
}
