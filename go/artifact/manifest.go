package artifact

import (
	"unicode/utf8"

	"github.com/topsinoty/topsi-lib/go/input"
	"github.com/topsinoty/topsi-lib/go/values"
)

type Import struct {
	Alias    string          `json:"alias" toml:"alias" validate:"required"`
	Contract values.Contract `json:"contract" toml:"contract"`
	Optional *bool           `json:"optional" toml:"optional" validate:"required"`
}

type Limits struct {
	MemoryBytes      uint64 `json:"memoryBytes" toml:"memory-bytes" validate:"gt=0"`
	Threads          uint64 `json:"threads" toml:"threads" validate:"gt=0"`
	OutstandingCalls uint64 `json:"outstandingCalls" toml:"outstanding-calls" validate:"gt=0"`
}

type Need struct {
	Target string `json:"target" toml:"target" validate:"required"`
	Action string `json:"action" toml:"action" validate:"required"`
}

type Manifest struct {
	Name     string            `json:"name" toml:"name" validate:"required"`
	Version  string            `json:"version" toml:"version" validate:"required"`
	Profile  string            `json:"profile" toml:"profile" validate:"required"`
	ImagePin string            `json:"imagePin" toml:"image-pin" validate:"required"`
	Imports  []Import          `json:"imports" toml:"imports" validate:"required,unique=Alias,dive"`
	Exports  []values.Contract `json:"exports" toml:"exports" validate:"required,dive"`
	Needs    []Need            `json:"needs" toml:"needs" validate:"required,unique,dive"`
	Limits   Limits            `json:"limits" toml:"limits"`
}

func parse(source []byte) (Manifest, error) {
	manifest, err := input.TOML[Manifest](source, values.Invalid)

	if err != nil || !utf8.Valid(source) || manifest.exportsTwice() {
		return Manifest{}, values.Invalid
	}

	return manifest, nil
}

func (manifest Manifest) exportsTwice() bool {
	exported := map[values.Contract]bool{}

	for _, found := range manifest.Exports {
		found.Pin = ""
		exported[found] = true
	}

	return len(exported) != len(manifest.Exports)
}
