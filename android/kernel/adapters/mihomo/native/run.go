// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/metacubex/mihomo/config"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
	"github.com/metacubex/mihomo/listener"
	IN "github.com/metacubex/mihomo/listener/inbound"
	"github.com/metacubex/mihomo/log"
)

func parseConfigForTest(rawConfig []byte) (*config.Config, error) {
	return config.Parse(rawConfig)
}

// run starts the core and blocks until the shell/core signals it to stop.
func run(opts options, bindings hostBindings, rawConfig []byte) error {
	tunOwned := opts.tunFd >= 0
	defer func() {
		if tunOwned {
			_ = syscall.Close(opts.tunFd)
		}
	}()

	if opts.home == "" {
		return fmt.Errorf("missing required --home")
	}

	// Armed before any kernel state is installed; buffered so a stop landing mid-startup is
	// latched for the next checkpoint instead of skipping teardown.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	if stopped(signals) {
		return nil
	}
	if len(rawConfig) == 0 {
		// config.Parse fills an empty document with defaults instead of erroring, bringing up a core
		// that routes nothing while looking healthy.
		return fmt.Errorf("empty config for mode %q", opts.mode)
	}

	installHooks(opts.sdk, opts.mode == "vpn", bindings)

	cfg, err := config.Parse(rawConfig)
	if err != nil {
		return fmt.Errorf("parse compiled config: %w", err)
	}
	if opts.tunFd >= 0 {
		for _, named := range cfg.Listeners {
			if _, ok := named.(*IN.Tun); ok {
				return fmt.Errorf("listeners: `type: tun` cannot be combined with the inherited TUN descriptor")
			}
		}
	}
	if opts.configPassthrough {
		// The private host controller is only needed when the profile has no Unix controller.
		if cfg.Controller.ExternalControllerUnix == "" {
			cfg.Controller.ExternalControllerUnix = opts.controller
		}
	} else {
		// ApplyConfig re-applies the profile's log level.
		cfg.General.LogLevel = log.ERROR
	}
	if !opts.configPassthrough && (opts.controller != "" || opts.controllerHttp != "") {
		// The launcher owns controller access; drop every profile-supplied
		// TCP/TLS/pipe/unix listener so preview and VPN never expose an unauthenticated port.
		cfg.Controller.ExternalController = ""
		cfg.Controller.ExternalControllerTLS = ""
		cfg.Controller.ExternalControllerPipe = ""
		cfg.Controller.ExternalControllerUnix = ""
		if opts.controller != "" {
			cfg.Controller.ExternalControllerUnix = opts.controller
		}
		if opts.controllerHttp != "" {
			cfg.Controller.ExternalController = opts.controllerHttp
			if opts.controllerSecret != "" {
				cfg.Controller.Secret = opts.controllerSecret
			}
		}
	}
	if opts.mode == "preview" {
		// Preview only evaluates the config through the REST controller; the profile must not
		// open a TUN device, bind DNS listeners, or require root routing.
		cfg.General.Tun.Enable = false
		cfg.DNS.Listen = ""
		for name, named := range cfg.Listeners {
			if _, ok := named.(*IN.Tun); ok {
				delete(cfg.Listeners, name)
			}
		}
	}
	if opts.tunFd >= 0 {
		if err := configureTun(cfg, opts); err != nil {
			return fmt.Errorf("configure tun: %w", err)
		}
	}
	if stopped(signals) {
		return nil
	}

	// Ownership of opts.tunFd passes into sing_tun inside ApplyConfig.
	tunOwned = false
	hub.ApplyConfig(cfg)

	// ReCreateTun reports failure only by logging and flipping Enable off, so a core that asked
	// for a tun and did not get one would otherwise look healthy to the launcher.
	if cfg.General.Tun.Enable && !listener.GetTunConf().Enable {
		executor.Shutdown()
		return fmt.Errorf("tun listener failed to start; see core.log")
	}

	<-signals
	// Unwinds listeners (including root tun ip rules) and the fake-ip pool, each self-guarding.
	// The VpnService child also arrives here through SIGTERM so selector state can be persisted.
	executor.Shutdown()
	return nil
}

// stopped reports a latched stop without blocking: blocking syscalls restart after a signal
// (SA_RESTART), so startup relies on checkpoints rather than EINTR.
func stopped(signals <-chan os.Signal) bool {
	select {
	case <-signals:
		return true
	default:
		return false
	}
}
