package parser

import (
	"strings"
	"testing"

	"pipespec/internal/ast"
	"pipespec/internal/lexer"
)

func TestParseDeployService(t *testing.T) {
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

	l := lexer.New(input)
	p := New(l)
	prog := p.ParseProgram()

	if len(p.Errors()) > 0 {
		t.Fatalf("errores sintácticos inesperados:\n%s", strings.Join(p.Errors(), "\n"))
	}

	if len(prog.Pipelines) != 1 {
		t.Fatalf("se esperaba 1 pipeline, se obtuvieron %d", len(prog.Pipelines))
	}

	pl := prog.Pipelines[0]
	if pl.Name.Value != "deploy-service" {
		t.Fatalf("nombre de pipeline incorrecto: %q", pl.Name.Value)
	}
	if len(pl.Variables) != 3 {
		t.Fatalf("se esperaban 3 variables declaradas, se obtuvieron %d", len(pl.Variables))
	}
	if pl.Variables[0].Name.Value != "branch" || pl.Variables[1].Name.Value != "dry_run" || pl.Variables[2].Name.Value != "max_retries" {
		t.Fatalf("variables declaradas incorrectas: %+v", pl.Variables)
	}
	if len(pl.Stages) != 3 {
		t.Fatalf("se esperaban 3 etapas, se obtuvieron %d", len(pl.Stages))
	}

	deploy := pl.Stages[2]
	if deploy.Name.Value != "deploy" {
		t.Fatalf("etapa 2 esperada 'deploy', se obtuvo %q", deploy.Name.Value)
	}
	if len(deploy.DependsOn) != 1 || deploy.DependsOn[0].Value != "test" {
		t.Fatalf("dependencias de 'deploy' incorrectas: %+v", deploy.DependsOn)
	}
	if deploy.Image == nil || deploy.Image.Value.Value != "alpine/k8s:1.30" {
		t.Fatalf("imagen de 'deploy' incorrecta: %+v", deploy.Image)
	}
	if deploy.Timeout == nil || deploy.Timeout.Value.Value != 180 {
		t.Fatalf("timeout de 'deploy' incorrecto: %+v", deploy.Timeout)
	}
	if deploy.When == nil || deploy.When.Condition == nil || deploy.When.Condition.Expr == nil {
		t.Fatalf("guarda 'when' de 'deploy' es nil")
	}

	gotExpr := deploy.When.Condition.Expr.String()
	wantExpr := `(((branch == "main") || (branch == "release")) && (dry_run == false))`
	if gotExpr != wantExpr {
		t.Fatalf("AST de guarda incorrecto:\n  esperado: %s\n  obtenido: %s", wantExpr, gotExpr)
	}

	if deploy.Exec == nil || len(deploy.Exec.Commands) != 1 || deploy.Exec.Commands[0].Value != "kubectl apply -f deploy/" {
		t.Fatalf("bloque exec de 'deploy' incorrecto: %+v", deploy.Exec)
	}

	tree := ast.RenderTree(prog)
	if !strings.Contains(tree, `PipelineDecl "deploy-service"`) || !strings.Contains(tree, `VarAssignStmt branch = "main"`) || !strings.Contains(tree, `InfixExpression (&&)`) {
		t.Fatalf("el árbol renderizado no contiene los nodos esperados:\n%s", tree)
	}
}

func TestOperatorPrecedenceAndParentheses(t *testing.T) {
	input := `pipeline "ci":
    stage "release":
        image = "alpine:3.20"
        when = [[ env == "prod" || (branch == "main" && tag != "") ]]
        exec:
            "echo step1"
            "echo step2"`

	p := New(lexer.New(input))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("errores inesperados:\n%s", strings.Join(p.Errors(), "\n"))
	}

	st := prog.Pipelines[0].Stages[0]
	got := st.When.Condition.Expr.String()
	want := `((env == "prod") || ((branch == "main") && (tag != "")))`
	if got != want {
		t.Fatalf("precedencia incorrecta:\n  esperado: %s\n  obtenido: %s", want, got)
	}

	if len(st.Exec.Commands) != 2 {
		t.Fatalf("se esperaban 2 comandos en exec, se obtuvieron %d", len(st.Exec.Commands))
	}
}

func TestSyntaxErrorDetection(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name: "falta dos puntos en pipeline",
			input: `pipeline "bad"
    stage "a":
        image = "img"
        exec:
            "cmd"`,
		},
		{
			name: "guarda vacía",
			input: `pipeline "bad":
    stage "a":
        image = "img"
        when = [[ ]]
        exec:
            "cmd"`,
		},
		{
			name: "propiedad desconocida",
			input: `pipeline "bad":
    stage "a":
        image = "img"
        retries = 3
        exec:
            "cmd"`,
		},
		{
			name: "error en cabecera de stage con recuperación",
			input: `pipeline "p":
    stage 123:
        image = "x"
    stage "ok":
        image = "golang:1.24"
        exec:
            "go test ./..."`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := New(lexer.New(tc.input))
			prog := p.ParseProgram()
			if len(p.Errors()) == 0 {
				t.Fatalf("se esperaban errores sintácticos en %q", tc.name)
			}
			if tc.name == "error en cabecera de stage con recuperación" {
				if len(prog.Pipelines) != 1 || len(prog.Pipelines[0].Stages) != 1 || prog.Pipelines[0].Stages[0].Name.Value != "ok" {
					t.Fatalf("la recuperación de error en stage falló: %+v", prog)
				}
			}
		})
	}
}
