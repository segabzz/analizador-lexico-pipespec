package validator

import (
	"reflect"
	"strings"
	"testing"

	"pipespec/internal/lexer"
	"pipespec/internal/parser"
)

func parseInput(t *testing.T, input string) *Report {
	t.Helper()
	p := parser.New(lexer.New(input))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("errores sintácticos inesperados:\n%s", strings.Join(p.Errors(), "\n"))
	}
	return Validate(prog)
}

func TestValidateValidDeployService(t *testing.T) {
	input := `pipeline "deploy-service":
    branch = "main"
    dry_run = false
    max_retries = 3

    stage "lint":
        image = "golang:1.24"
        exec:
            "golangci-lint run"

    stage "test" depends_on ["lint"]:
        image = "golang:1.24"
        timeout = 300
        exec:
            "go test -v ./..."

    stage "deploy" depends_on ["test"]:
        image = "alpine/k8s:1.30"
        timeout = 180
        when = [[ (branch == "main" || branch == "release") && dry_run == false ]]
        exec:
            "kubectl apply -f deploy/"`

	rep := parseInput(t, input)
	if !rep.IsValid() {
		t.Fatalf("se esperaba validación exitosa, se obtuvieron errores:\n%s", strings.Join(rep.Errors, "\n"))
	}

	if len(rep.Pipelines) != 1 {
		t.Fatalf("se esperaba 1 resumen de pipeline, se obtuvieron %d", len(rep.Pipelines))
	}

	if len(rep.Pipelines[0].Symbols) != 3 {
		t.Fatalf("se esperaban 3 símbolos registrados, se obtuvieron %d", len(rep.Pipelines[0].Symbols))
	}

	wantOrder := []string{"lint", "test", "deploy"}
	if !reflect.DeepEqual(rep.Pipelines[0].ExecutionOrder, wantOrder) {
		t.Fatalf("orden topológico incorrecto: esperado %v, obtenido %v", wantOrder, rep.Pipelines[0].ExecutionOrder)
	}
}

func TestValidateOutOfOrderStagesTopologicalSort(t *testing.T) {
	input := `pipeline "out-of-order":
    stage "deploy" depends_on ["build", "test"]:
        image = "alpine:3.20"
        exec:
            "echo deploy"

    stage "test" depends_on ["build"]:
        image = "golang:1.24"
        exec:
            "go test ./..."

    stage "build":
        image = "golang:1.24"
        exec:
            "go build ./..."`

	rep := parseInput(t, input)
	if !rep.IsValid() {
		t.Fatalf("errores inesperados: %v", rep.Errors)
	}

	order := rep.Pipelines[0].ExecutionOrder
	pos := make(map[string]int)
	for i, name := range order {
		pos[name] = i
	}
	if !(pos["build"] < pos["test"] && pos["test"] < pos["deploy"]) {
		t.Fatalf("el orden topológico no respeta dependencias: %v", order)
	}
}

func TestValidateDependencyCycle(t *testing.T) {
	input := `pipeline "cyclic":
    stage "lint" depends_on ["deploy"]:
        image = "golang:1.24"
        exec:
            "golangci-lint run"

    stage "test" depends_on ["lint"]:
        image = "golang:1.24"
        exec:
            "go test ./..."

    stage "deploy" depends_on ["test"]:
        image = "alpine/k8s:1.30"
        exec:
            "kubectl apply -f deploy/"`

	rep := parseInput(t, input)
	if rep.IsValid() {
		t.Fatalf("se esperaba error por ciclo de dependencias")
	}

	joined := strings.Join(rep.Errors, "\n")
	if !strings.Contains(joined, "ciclo de dependencias") {
		t.Fatalf("el error no reporta ciclo de dependencias:\n%s", joined)
	}
}

func TestValidateSemanticErrors(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantError string
	}{
		{
			name: "dependencia inexistente",
			input: `pipeline "p":
    stage "deploy" depends_on ["ghost"]:
        image = "alpine:3.20"
        exec:
            "echo hi"`,
			wantError: `no existe en el pipeline`,
		},
		{
			name: "etapa duplicada",
			input: `pipeline "p":
    stage "build":
        image = "golang:1.24"
        exec:
            "go build"
    stage "build":
        image = "golang:1.24"
        exec:
            "go build"`,
			wantError: `etapa duplicada`,
		},
		{
			name: "falta image y exec",
			input: `pipeline "p":
    stage "empty":
        timeout = 0`,
			wantError: `obligatoriamente la propiedad 'image'`,
		},
		{
			name: "timeout igual a cero",
			input: `pipeline "p":
    stage "zero":
        image = "golang:1.24"
        timeout = 0
        exec:
            "echo ok"`,
			wantError: `debe ser mayor a 0`,
		},
		{
			name: "variable redeclarada",
			input: `pipeline "p":
    branch = "main"
    branch = "dev"
    stage "lint":
        image = "golang:1.24"
        exec:
            "golangci-lint run"`,
			wantError: `variable redeclarada`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := parseInput(t, tc.input)
			if rep.IsValid() {
				t.Fatalf("se esperaba error en %q", tc.name)
			}
			joined := strings.Join(rep.Errors, "\n")
			if !strings.Contains(joined, tc.wantError) {
				t.Fatalf("se esperaba %q en errores, se obtuvo:\n%s", tc.wantError, joined)
			}
		})
	}
}
