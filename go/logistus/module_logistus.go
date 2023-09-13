package logistus

import (
	"github.com/sneat-co/sneat-go-core/modules"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/api4logist"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/const4logistus"
)

func RegisterModule(args modules.RegistrationArgs) modules.Module {
	m := logistusModule{}
	m.Register(args)
	return m
}

var _ modules.Module = (*logistusModule)(nil)

type logistusModule struct {
}

// ID returns an unique identifier for this logistusModule.
func (m logistusModule) GetID() string {
	return const4logistus.ModuleID
}

// Register registers the logistusModule's handlers to the httpRouter.
func (m logistusModule) Register(args modules.RegistrationArgs) {
	api4logist.RegisterLogistRoutes(args.Handle())
}
