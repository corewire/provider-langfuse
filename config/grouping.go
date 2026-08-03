package config

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// SingleGroup keeps all managed resources under the provider root group.
func SingleGroup() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		r.ShortGroup = ""
	}
}
