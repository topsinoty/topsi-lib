package wire

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/types"
)

func ToManifest(given artifact.Manifest) types.Manifest {
	return types.Manifest{
		Name:     types.ID(given.Name),
		Version:  types.ID(given.Version),
		Profile:  types.ID(given.Profile),
		ImagePin: types.ID(given.ImagePin),
		Imports:  types.Imports(cm.ToList(Each(given.Imports, toImport))),
		Exports:  types.Contracts(cm.ToList(Each(given.Exports, ToContract))),
		Needs:    ToNeeds(given.Needs),
		Limits:   ToLimits(given.Limits),
	}
}

func ToNeeds(given []artifact.Need) types.Needs {
	return types.Needs(cm.ToList(Each(given, func(need artifact.Need) types.Need {
		return types.Need{Target: types.ID(need.Target), Action: types.ID(need.Action)}
	})))
}

func ToLimits(given artifact.Limits) types.Limits {
	return types.Limits{
		MemoryBytes:      types.Amount(given.MemoryBytes),
		Threads:          types.Amount(given.Threads),
		OutstandingCalls: types.Amount(given.OutstandingCalls),
	}
}

func toImport(given artifact.Import) types.Import {
	return types.Import{
		Alias:    types.ID(given.Alias),
		Contract: ToContract(given.Contract),
		Optional: *given.Optional,
	}
}
