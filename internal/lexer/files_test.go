package lexer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidFiles verifica que todos los programas de tests/valid se tokenicen sin errores léxicos.
func TestValidFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "tests", "valid", "*.pspec"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no se encontraron archivos en tests/valid: %v", err)
	}
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := TokenizeAll(string(src)); err != nil {
				t.Fatalf("no se esperaban errores léxicos:\n%v", err)
			}
		})
	}
}

// TestInvalidFiles verifica que cada archivo de tests/invalid produzca errores léxicos
// con número de línea y columna.
func TestInvalidFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "tests", "invalid", "*.pspec"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no se encontraron archivos en tests/invalid: %v", err)
	}
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			_, err = TokenizeAll(string(src))
			if err == nil {
				t.Fatal("se esperaban errores léxicos y no se obtuvo ninguno")
			}
			if !strings.Contains(err.Error(), "Línea") || !strings.Contains(err.Error(), "Col") {
				t.Fatalf("el error debe incluir línea y columna: %v", err)
			}
		})
	}
}
