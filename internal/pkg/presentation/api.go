package presentation

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/diwise/service-chassis/pkg/infrastructure/o11y"
	"github.com/diwise/service-chassis/pkg/infrastructure/o11y/logging"
	"github.com/diwise/service-chassis/pkg/infrastructure/o11y/tracing"
	"gitlab.goteborg.se/iot-cip/api-temporal/internal/pkg/presentation/auth"
	"gitlab.goteborg.se/iot-cip/api-temporal/internal/pkg/service"

	"go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("api-temporal")

func RegisterHandlers(ctx context.Context, serviceName string, rootMux *http.ServeMux, svc service.Service, policies io.Reader, isAuthEnabled bool) error {
	var err error
	var authenticator func(http.Handler) http.Handler

	if isAuthEnabled {
		authenticator, err = auth.NewAuthenticator(ctx, policies)
		if err != nil {
			return fmt.Errorf("failed to create api authenticator: %w", err)
		}
	} else {
		authenticator = auth.NewDisabledAuthenticator(ctx, []string{"default"})
	}

	const apiPrefix string = "/api"

	mux := http.NewServeMux()

	mux.HandleFunc("GET /entities", RetrieveEntitiesHandler(ctx, svc))
	mux.HandleFunc("POST /notifications", HandleNotification(ctx, svc))

	routeGroup := http.StripPrefix(apiPrefix, mux)
	rootMux.Handle("GET "+apiPrefix+"/", authenticator(routeGroup))

	return nil
}

func RetrieveEntitiesHandler(ctx context.Context, svc service.Service) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		ctx := r.Context()
		//allowedTenants := auth.GetAllowedTenantsFromContext(ctx)

		ctx, span := tracer.Start(ctx, "retrieve-entities")
		defer func() { tracing.RecordAnyErrorAndEndSpan(err, span) }()
		_, ctx, _ = o11y.AddTraceIDToLoggerAndStoreInContext(span, logging.GetFromContext(ctx), ctx)

		//TODO: hämta data från databasen
		// q := parseQueryParameters(r.URL.Query())
		// service.QueryEntities(ctx, q)

		w.WriteHeader(http.StatusOK)
	})
}

func HandleNotification(ctx context.Context, svc service.Service) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		ctx := r.Context()

		ctx, span := tracer.Start(ctx, "handle-notification")
		defer func() { tracing.RecordAnyErrorAndEndSpan(err, span) }()
		_, ctx, _ = o11y.AddTraceIDToLoggerAndStoreInContext(span, logging.GetFromContext(ctx), ctx)

		defer r.Body.Close()

		// TODO: spara data i databasen
		svc.HandleNotification(ctx, r.Body)

		w.WriteHeader(http.StatusOK)
	})
}
