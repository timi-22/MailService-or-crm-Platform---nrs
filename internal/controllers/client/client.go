// internal/controllers/client/client.go
// Stub — v2 client concept removed. Recipients are now in the recipients table.
package client_controller

import "go.uber.org/zap"

type Controller struct{ logger *zap.Logger }

func New(logger *zap.Logger) *Controller { return &Controller{logger: logger} }
