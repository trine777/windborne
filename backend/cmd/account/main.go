package main

import (
	"github.com/windborne/backend/internal/account"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

func main() {
	service.Run(config.ServiceAccount, account.Build)
}
