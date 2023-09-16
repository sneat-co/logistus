package logistus

import (
	"github.com/sneat-co/sneat-go-core/modules"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/api4logist"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/const4logistus"
)

func Module() modules.Module {
	return modules.NewModule(const4logistus.ModuleID, api4logist.RegisterHttpRoutes)
}
