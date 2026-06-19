package logistus

import (
	"github.com/sneat-co/logistus/backend/api4logist"
	"github.com/sneat-co/logistus/backend/const4logistus"
	"github.com/sneat-co/sneat-go-core/modules"
)

func Module() modules.Module {
	return modules.NewModule(const4logistus.ModuleID, api4logist.RegisterHttpRoutes)
}
