package main

import (
	"context"
	"net/http"

	"github.com/windborne/backend/internal/gateway"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	service.Run(config.ServiceGateway, func(rt *service.Runtime, mux *http.ServeMux) ([]func(context.Context), error) {
		handler := gateway.New(rt.Cfg)
		handler.SetMetrics(gateway.NewMetrics(rt.Metrics))
		handler.Register(mux)
		return nil, nil
	})
}
