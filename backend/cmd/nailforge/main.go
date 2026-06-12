package main

import (
	"github.com/windborne/backend/internal/nailforge"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	service.Run(config.ServiceNailforge, nailforge.Build)
}
