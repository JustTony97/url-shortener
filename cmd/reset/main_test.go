package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerator(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module testpkg\n\ngo 1.21\n"), 0644)
	if err != nil {
		t.Fatalf("не удалось создать go.mod: %v", err)
	}

	src := `package testpkg

// generate:reset
type Sample struct {
	i     int
	str   string
	strP  *string
	s     []int
	m     map[string]string
	child *Sample
}
`
	err = os.WriteFile(filepath.Join(dir, "sample.go"), []byte(src), 0644)
	if err != nil {
		t.Fatalf("не удалось создать sample.go: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("не удалось получить текущую директорию: %v", err)
	}

	err = os.Chdir(dir)
	if err != nil {
		t.Fatalf("не удалось перейти во временную директорию %s: %v", dir, err)
	}

	t.Cleanup(func() {
		err := os.Chdir(origDir)
		if err != nil {
			t.Errorf("не удалось вернуться в директорию %s: %v", origDir, err)
		}
	})

	main()

	genBytes, err := os.ReadFile(filepath.Join(dir, "reset.gen.go"))
	if err != nil {
		t.Fatalf("reset.gen.go не создался: %v", err)
	}

	genCode := string(genBytes)
	for _, want := range []string{
		"func (r *Sample) Reset()",
		"r.i = 0",
		`r.str = ""`,
		`*r.strP = ""`,
		"r.s = r.s[:0]",
		"clear(r.m)",
		"resetter.Reset()",
	} {
		if !strings.Contains(genCode, want) {
			t.Errorf("в сгенерированном коде не найдено %q\nКод:\n%s", want, genCode)
		}
	}

	out, err := exec.Command("go", "build", "./...").CombinedOutput()
	if err != nil {
		t.Fatalf("сгенерированный код не компилируется: %v\n%s", err, out)
	}
}
