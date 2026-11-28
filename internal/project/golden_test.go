package project

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "reescreve os arquivos golden")

// TestFixturesGolden lê cada projeto de testdata/ e compara o Report com testdata/<nome>.golden.json.
// O fs.FS é a própria testdata/, então a busca sobe só até ela (não chega ao go.mod do repositório).
func TestFixturesGolden(t *testing.T) {
	fsys := os.DirFS("testdata")
	data := projectData(t)
	for _, name := range []string{"node-pnpm", "python-uv", "go-toolchain", "rust", "dotnet", "java-maven", "mixed"} {
		t.Run(name, func(t *testing.T) {
			r := Scan(fsys, "/"+name, "", data)
			got, err := json.MarshalIndent(r, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			golden := filepath.Join("testdata", name+".golden.json")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (rode com -update)", err)
			}
			if string(got) != string(want) {
				t.Errorf("%s difere do golden (rode com -update):\n%s", name, got)
			}
		})
	}
}
