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

func same(made, held string) bool {
	for _, entry := range must(os.ReadDir(made)) {
		found, err := os.ReadFile(filepath.Join(held, entry.Name()))

		if err != nil || !bytes.Equal(found, must(os.ReadFile(filepath.Join(made, entry.Name())))) {
			return false
		}
	}

	return true
}

func generate(wit, root string) string {
	scratch := must(os.MkdirTemp("", "bind-"))
	command := exec.Command("wit-bindgen-go", "generate", "--world", "module", "--out", scratch, "--package-root", root, wit)
	command.Stderr = os.Stderr
	check(command.Run())

	return scratch
}

func project(folder string) string {
	if _, err := os.Stat(filepath.Join(folder, "manifest.toml")); err == nil || filepath.Dir(folder) == folder {
		return folder
	}

	return project(filepath.Dir(folder))
}

func main() {
	here := must(os.Getwd())
	made := filepath.Join(project(here), "modules")

	if output("go", "list", ".") == library {
		types(filepath.Join(made, "wit"), here)

		return
	}

	out := filepath.Join(made, "bindings")
	module := strings.Fields(output("go", "list", "-f", "{{.Module.Path}} {{.Module.Dir}}", "."))
	root := module[0] + "/" + filepath.ToSlash(must(filepath.Rel(module[1], out)))
	scratch := generate(filepath.Join(made, "wit"), root)
	shared := filepath.Join(scratch, "os", "types", "types")

	if !same(shared, output("go", "list", "-f", "{{.Dir}}", library)) {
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

func types(wit, into string) {
	world := must(os.MkdirTemp("", "types-"))
	check(os.CopyFS(world, os.DirFS(wit)))

	shared := strings.TrimSuffix(strings.Fields(string(must(os.ReadFile(filepath.Join(wit, "deps", "types.wit")))))[1], ";")
	declared := "package oscli:app;\n\nworld module {\n    import " + strings.Replace(shared, "@", "/types@", 1) + ";\n}\n"
	check(os.WriteFile(filepath.Join(world, "world.wit"), []byte(declared), 0o644))

	scratch := generate(world, "types")
	made := filepath.Join(scratch, "os", "types", "types")

	for _, entry := range must(os.ReadDir(made)) {
		check(os.WriteFile(filepath.Join(into, entry.Name()), must(os.ReadFile(filepath.Join(made, entry.Name()))), 0o644))
	}

	check(os.RemoveAll(scratch))
	check(os.RemoveAll(world))
}
