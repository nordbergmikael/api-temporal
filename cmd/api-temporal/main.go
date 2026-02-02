package main

import (
	"context"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/diwise/service-chassis/pkg/infrastructure/buildinfo"
	"github.com/diwise/service-chassis/pkg/infrastructure/env"
	k8shandlers "github.com/diwise/service-chassis/pkg/infrastructure/net/http/handlers"
	"github.com/diwise/service-chassis/pkg/infrastructure/o11y"
	"github.com/diwise/service-chassis/pkg/infrastructure/servicerunner"
	"gitlab.goteborg.se/iot-cip/api-temporal/internal/pkg/presentation"
	"gitlab.goteborg.se/iot-cip/api-temporal/internal/pkg/service"
)

const serviceName string = "api-temporal"

var serviceVersion string

func defaultFlags() flagMap {
	return flagMap{
		listenAddress:      "0.0.0.0",
		servicePort:        "8080",
		controlPort:        "8000",
		policiesFile:       "/opt/iot-cip/config/authz.rego",
		contextbrokerUrl:   "http://context-broker",
		isAuthEnabled:      "true",
		oauth2ClientId:     "",
		oauth2ClientSecret: "",
		oauth2TokenUrl:     "",
		oauth2InsecureURL:  "true",
	}
}

func main() {
	ctx, flags := parseExternalConfig(context.Background(), defaultFlags())

	serviceVersion = buildinfo.SourceVersion()
	ctx, log, cleanup := o11y.Init(ctx, serviceName, serviceVersion, "json")
	defer cleanup()

	policies, err := os.Open(flags[policiesFile])
	exitIf(err, log, "unable to open opa policy file")

	ctx, cancel := context.WithCancel(ctx)

	cfg := &appConfig{
		cancel: cancel,
	}

	runner, err := initialize(ctx, flags, cfg, policies)
	exitIf(err, log, "failed to initialize service runner")

	err = runner.Run(ctx)
	exitIf(err, log, "failed to start service runner")
}

func parseExternalConfig(ctx context.Context, flags flagMap) (context.Context, flagMap) {
	// Allow environment variables to override certain defaults
	envOrDef := env.GetVariableOrDefault

	flags[servicePort] = envOrDef(ctx, "SERVICE_PORT", flags[servicePort])
	flags[controlPort] = envOrDef(ctx, "CONTROL_PORT", flags[controlPort])
	flags[contextbrokerUrl] = envOrDef(ctx, "CTX_BROKER_URL", flags[contextbrokerUrl])
	flags[isAuthEnabled] = envOrDef(ctx, "USE_AUTH", flags[isAuthEnabled])

	flags[oauth2TokenUrl] = envOrDef(ctx, "OAUTH2_TOKEN_URL", flags[oauth2TokenUrl])
	flags[oauth2ClientId] = envOrDef(ctx, "OAUTH2_CLIENT_ID", flags[oauth2ClientId])
	flags[oauth2ClientSecret] = envOrDef(ctx, "OAUTH2_CLIENT_SECRET", flags[oauth2ClientSecret])
	flags[oauth2InsecureURL] = envOrDef(ctx, "OAUTH2_REALM_INSECURE", flags[oauth2InsecureURL])

	apply := func(f flagType) func(string) error {
		return func(value string) error {
			flags[f] = value
			return nil
		}
	}

	// Allow command line arguments to override defaults and environment variables
	flag.Func("broker", "url to context-broker", apply(contextbrokerUrl))
	flag.Func("policies", "an authorization policy file", apply(policiesFile))
	flag.Parse()

	return ctx, flags
}

func initialize(ctx context.Context, flags flagMap, cfg *appConfig, policies io.ReadCloser) (servicerunner.Runner[appConfig], error) {
	defer policies.Close()

	probes := map[string]k8shandlers.ServiceProber{}

	var svc service.Service

	_, runner := servicerunner.New(ctx, *cfg,
		webserver("control", listen(flags[listenAddress]), port(flags[controlPort]),
			pprof(), liveness(func() error { return nil }), readiness(probes),
		),
		webserver("public", listen(flags[listenAddress]), port(flags[servicePort]),
			muxinit(func(ctx context.Context, identifier string, port string, cfg *appConfig, handler *http.ServeMux) error {
				defer policies.Close()

				presentation.RegisterHandlers(ctx, serviceName, handler, svc, policies, flags[isAuthEnabled] != "false")

				return nil
			}),
		),
		oninit(func(ctx context.Context, cfg *appConfig) error {
			var err error

			svc = service.New(ctx)

			return err
		}),
		onstarting(func(ctx context.Context, cfg *appConfig) (err error) {
			return nil
		}),
		onshutdown(func(ctx context.Context, cfg *appConfig) error {
			cfg.cancel()
			return nil
		}),
	)

	return runner, nil
}

func exitIf(err error, logger *slog.Logger, msg string, args ...any) {
	if err != nil {
		logger.With(args...).Error(msg, "err", err.Error())
		time.Sleep(2 * time.Second) // Allow time for log to be sent
		os.Exit(1)
	}
}
