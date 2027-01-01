package main

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const library = "github.com/topsinoty/topsi-lib/go/types"

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func must[T any](value T, err error) T {
	check(err)
	return value
}

func output(name string, arguments ...string) string {
	return strings.TrimSpace(string(must(exec.Command(name, arguments...).Output())))
}

func generated(folder string) []byte {
	var all []byte

	for _, entry := range must(os.ReadDir(folder)) {
		all = append(all, must(os.ReadFile(filepath.Join(folder, entry.Name())))...)
	}

	return all
}

func project(folder string) string {
	if _, err := os.Stat(filepath.Join(folder, "manifest.toml")); err == nil || filepath.Dir(folder) == folder {
		return folder
	}

	return project(filepath.Dir(folder))
}

func main() {
	made := filepath.Join(project(must(os.Getwd())), "modules")
	out := filepath.Join(made, "bindings")
	module := strings.Fields(output("go", "list", "-f", "{{.Module.Path}} {{.Module.Dir}}", "."))
	root := module[0] + "/" + filepath.ToSlash(must(filepath.Rel(module[1], out)))
	wit := filepath.Join(made, "wit")
	scratch := must(os.MkdirTemp("", "bind-"))

	command := exec.Command("wit-bindgen-go", "generate", "--world", "module", "--out", scratch, "--package-root", root, wit)
	command.Stderr = os.Stderr
	check(command.Run())

	shared := filepath.Join(scratch, "os", "types", "types")

	if !bytes.Equal(generated(shared), generated(output("go", "list", "-f", "{{.Dir}}", library))) {
		log.Fatalf("os.types is not what %s holds: release topsi-lib with the new types first", library)
	}

	check(os.RemoveAll(out))

	for _, entry := range must(os.ReadDir(filepath.Join(scratch, "os"))) {
		if entry.Name() != "types" {
			bind(filepath.Join(scratch, "os", entry.Name(), entry.Name()), filepath.Join(out, entry.Name()), root)
		}
	}

	check(os.RemoveAll(scratch))
}

func bind(from, to, root string) {
	check(os.MkdirAll(to, 0o755))

	for _, entry := range must(os.ReadDir(from)) {
		text := string(must(os.ReadFile(filepath.Join(from, entry.Name()))))
		text = strings.ReplaceAll(text, `"`+root+`/os/types/types"`, `"`+library+`"`)
		check(os.WriteFile(filepath.Join(to, entry.Name()), []byte(text), 0o644))
	}
}
