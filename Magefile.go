//go:build mage
// +build mage

package main

import (
	// mage:import
	build "github.com/grafana/grafana-plugin-sdk-go/build"
	"github.com/magefile/mage/mg"
)

func init() {
	// Most 32-bit Raspberry Pi models have an ARMv6 architecture. (Pi Zero and 1 models)
	// All other models (2 Mod. B v1.2, 3 and 4) have an 64Bit ARMv8 architecture.
	// Only the Raspberry Pi 2 Mod. B has an ARMv7 architecture
	// To enable seamless installation for the raspberry pi zero the linux/arm build of the SDK targets ARMv6
	// (the Go default for cross compiling is ARMv7).
	err := build.SetBeforeBuildCallback(func(cfg build.Config) (build.Config, error) {
		if cfg.OS == "linux" && cfg.Arch == "arm" {
			if cfg.Env == nil {
				cfg.Env = map[string]string{}
			}
			cfg.Env["GOARM"] = "6"
		}
		return cfg, nil
	})
	if err != nil {
		panic(err)
	}
}

// FreeBSD builds the back-end plugin for FreeBSD (not included in the official BuildAll)
func FreeBSD() error {
	return build.Build{}.Custom("freebsd", "amd64")
}

// BuildAllAndMore builds all platforms of the official BuildAll (with linux/arm as ARMv6) and FreeBSD in parallel
func BuildAllAndMore() {
	mg.Deps(build.BuildAll, FreeBSD)
}
