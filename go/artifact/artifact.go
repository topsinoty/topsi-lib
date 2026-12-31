package artifact

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/topsinoty/topsi-lib/go/values"
)

const (
	manifestSection = "os-manifest"
	bundleSection   = "os-bundle"
	customID        = 0
	systemServices  = "os."
)

var (
	magic          = []byte{0, 'a', 's', 'm'}
	componentLayer = []byte{0x0d, 0, 1, 0}
	moduleLayer    = []byte{1, 0, 0, 0}
)

type Artifact struct {
	Manifest Manifest
	Image    []byte
	Bundles  [][]byte
}

func Read(artifact []byte) (Artifact, error) {
	header := reader{contents: artifact}

	if !bytes.Equal(header.take(4), magic) {
		return Artifact{}, values.Invalid
	}

	layer := header.take(4)

	if bytes.Equal(layer, moduleLayer) {
		return Artifact{}, values.Unsupported
	}

	if !bytes.Equal(layer, componentLayer) {
		return Artifact{}, values.Invalid
	}

	var manifests [][]byte

	found := Artifact{Image: make([]byte, 0, len(artifact))}

	kept := 0
	sections := reader{contents: artifact, at: header.at}

	for !sections.done() {
		start := sections.at
		id := sections.byte()
		contents := reader{contents: sections.take(sections.size())}

		if id == customID {
			switch contents.name() {
			case manifestSection:
				manifests = append(manifests, contents.rest())
			case bundleSection:
				if bundle := contents.rest(); introduced(bundle) {
					found.Bundles = append(found.Bundles, bundle)
				}
			default:
				continue
			}

			found.Image = append(found.Image, artifact[kept:start]...)
			kept = sections.at
		}

		if sections.broken || contents.broken {
			return Artifact{}, values.Invalid
		}
	}

	found.Image = append(found.Image, artifact[kept:]...)

	if len(manifests) != 1 {
		return Artifact{}, values.Invalid
	}

	manifest, err := parse(manifests[0])

	if err != nil {
		return Artifact{}, err
	}

	found.Manifest = manifest

	return found, nil
}

func introduced(bundle []byte) bool {
	var described struct{ Service string }

	return json.Unmarshal(bundle, &described) != nil || !strings.HasPrefix(described.Service, systemServices)
}
