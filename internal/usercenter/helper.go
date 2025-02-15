package usercenter

import (
	genericoptions "github.com/ashwinyue/monster/pkg/options"
)

func scheme(opts *genericoptions.TLSOptions) string {
	scheme := "http"
	if opts != nil && opts.UseTLS {
		scheme = "https"
	}

	return scheme
}
