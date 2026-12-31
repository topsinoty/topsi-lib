package test_test

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"testing"

	"github.com/topsinoty/topsi-lib/go/artifact"
	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/wire"
)

const manifestText = `name = "demo"
version = "1"
profile = "web"
image-pin = "sha256:any"
imports = [{ alias = "demo:b/b@1", optional = false, contract = { service = "demo#B", version = "1", pin = "b" } }]
exports = [{ service = "demo#A", version = "1", pin = "a" }]
needs = [{ target = "os.process#Process", action = "Spawn" }]
limits = { memory-bytes = 1000, threads = 1, outstanding-calls = 4 }
`

var (
	header = []byte{0, 'a', 's', 'm', 0x0d, 0, 1, 0}
	image  = slices.Concat(header, section(1, []byte{1, 2, 3}), custom("name", []byte("kept")))
)

func section(id byte, contents []byte) []byte {
	return slices.Concat([]byte{id}, binary.AppendUvarint(nil, uint64(len(contents))), contents)
}

func custom(name string, contents []byte) []byte {
	return section(0, slices.Concat(binary.AppendUvarint(nil, uint64(len(name))), []byte(name), contents))
}

func packed(manifests ...string) []byte {
	found := slices.Clone(image)

	for _, manifest := range manifests {
		found = append(found, custom("os-manifest", []byte(manifest))...)
	}

	return found
}

func Test_reading_an_artifact_gives_its_manifest_its_image_and_the_bundles_it_introduces_in_order(t *testing.T) {
	contents := slices.Concat(
		image[:len(header)],
		custom("os-bundle", []byte("first")),
		custom("os-bundle", []byte(`{"service":"os.process#Process","version":"1"}`)),
		image[len(header):],
		custom("os-manifest", []byte(manifestText)),
		custom("os-bundle", []byte("second")),
	)

	read, err := artifact.Read(contents)
	test.Expect(t, err, "ok")

	if !bytes.Equal(read.Image, image) {
		t.Errorf("image %v, want %v", read.Image, image)
	}

	if !slices.EqualFunc(read.Bundles, [][]byte{[]byte("first"), []byte("second")}, bytes.Equal) {
		t.Errorf("bundles %q", read.Bundles)
	}

	typed := wire.ToManifest(read.Manifest)

	if typed.Name != "demo" || typed.Limits.Threads != 1 || typed.Needs.Len() != 1 ||
		typed.Imports.Slice()[0].Contract.Service != "demo#B" || typed.Exports.Slice()[0].Pin != "a" {
		t.Errorf("manifest %+v", typed)
	}
}

func Test_reading_refuses_what_is_not_a_component_with_one_whole_manifest(t *testing.T) {
	refused := map[string][]byte{
		"not wasm":       slices.Concat([]byte("nope"), packed(manifestText)[4:]),
		"unknown layer":  slices.Concat(header[:4], []byte{9, 9, 9, 9}, packed(manifestText)[8:]),
		"no manifest":    packed(),
		"two manifests":  packed(manifestText, manifestText),
		"cut section":    packed(manifestText)[:len(packed(manifestText))-3],
		"missing field":  packed(strings.Replace(manifestText, `version = "1"`, "", 1)),
		"unknown field":  packed(manifestText + "extra = 1\n"),
		"not utf-8":      packed(strings.Replace(manifestText, "demo", "\xff", 1)),
		"exported twice": packed(strings.Replace(manifestText, `pin = "a" }]`, `pin = "a" }, { service = "demo#A", version = "1", pin = "c" }]`, 1)),
		"no threads":     packed(strings.Replace(manifestText, "threads = 1", "threads = 0", 1)),
	}

	for name, contents := range refused {
		_, err := artifact.Read(contents)

		if err == nil || err.Error() != "INVALID" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func Test_a_core_module_is_unsupported_rather_than_invalid(t *testing.T) {
	_, err := artifact.Read(slices.Concat(header[:4], []byte{1, 0, 0, 0}, packed(manifestText)[8:]))
	test.Expect(t, err, "UNSUPPORTED")
}
