package event

import (
	"log/slog"
)

// SystemHandler processes well-known kernel events.
type SystemHandler struct {
	bus    *Bus
	logger *slog.Logger
}

// NewSystemHandler creates a SystemHandler and registers subscriptions.
func NewSystemHandler(bus *Bus, logger *slog.Logger) *SystemHandler {
	h := &SystemHandler{bus: bus, logger: logger}
	h.register()
	return h
}

func (h *SystemHandler) register() {
	// Log all module lifecycle events.
	for _, eventType := range []string{
		TypeModuleInstalled,
		TypeModuleUninstalled,
		TypeModuleEnabled,
		TypeModuleDisabled,
		TypeModuleError,
		TypeModuleLoadFailed,
	} {
		et := eventType // capture
		h.bus.Subscribe(et, func(event *Event) error {
			h.logger.Info("module lifecycle event",
				"event", et,
				"tenant", event.TenantID,
				"data", event.Data,
			)
			return nil
		})
	}

	// Log auth events.
	for _, eventType := range []string{
		TypeAuthLogin,
		TypeAuthLogout,
		TypeAuthFailed,
	} {
		et := eventType
		h.bus.Subscribe(et, func(event *Event) error {
			h.logger.Info("auth event",
				"event", et,
				"tenant", event.TenantID,
				"user", event.Metadata.UserID,
			)
			return nil
		})
	}
}
