package main

import (
	_ "k8s.io/component-base/metrics/prometheus/clientgo" // load all the prometheus client-go plugins
	_ "k8s.io/component-base/metrics/prometheus/version"  // for version metric registration

	"github.com/ashwinyue/monster/cmd/monster-pump/app"
)

func main() {
	app.NewApp("monster-pump").Run()
}
