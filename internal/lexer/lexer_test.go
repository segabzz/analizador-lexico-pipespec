package lexer

import (
	"testing"

	"pipespec/internal/token"
)

func TestTokenizeDeployService(t *testing.T) {
	input := `pipeline "deploy-service":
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
        when = [[ branch == "main" && dry_run == false ]]
        exec:
            "kubectl apply -f deploy/"`

	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.PIPELINE, "pipeline"},
		{token.STRING, "deploy-service"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.STAGE, "stage"},
		{token.STRING, "lint"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.IMAGE, "image"},
		{token.ASSIGN, "="},
		{token.STRING, "golang:1.24"},
		{token.NEWLINE, `\n`},
		{token.EXEC, "exec"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.STRING, "golangci-lint run"},
		{token.NEWLINE, `\n`},
		{token.DEDENT, "Virtual"},
		{token.DEDENT, "Virtual"},

		{token.STAGE, "stage"},
		{token.STRING, "test"},
		{token.DEPENDS_ON, "depends_on"},
		{token.LBRACKET, "["},
		{token.STRING, "lint"},
		{token.RBRACKET, "]"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.IMAGE, "image"},
		{token.ASSIGN, "="},
		{token.STRING, "golang:1.24"},
		{token.NEWLINE, `\n`},
		{token.TIMEOUT, "timeout"},
		{token.ASSIGN, "="},
		{token.INTEGER, "300"},
		{token.NEWLINE, `\n`},
		{token.EXEC, "exec"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.STRING, "go test -v ./..."},
		{token.NEWLINE, `\n`},
		{token.DEDENT, "Virtual"},
		{token.DEDENT, "Virtual"},

		{token.STAGE, "stage"},
		{token.STRING, "deploy"},
		{token.DEPENDS_ON, "depends_on"},
		{token.LBRACKET, "["},
		{token.STRING, "test"},
		{token.RBRACKET, "]"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.IMAGE, "image"},
		{token.ASSIGN, "="},
		{token.STRING, "alpine/k8s:1.30"},
		{token.NEWLINE, `\n`},
		{token.TIMEOUT, "timeout"},
		{token.ASSIGN, "="},
		{token.INTEGER, "180"},
		{token.NEWLINE, `\n`},
		{token.WHEN, "when"},
		{token.ASSIGN, "="},
		{token.DOUBLE_LBRACKET, "[["},
		{token.IDENT, "branch"},
		{token.EQ, "=="},
		{token.STRING, "main"},
		{token.AND, "&&"},
		{token.IDENT, "dry_run"},
		{token.EQ, "=="},
		{token.BOOLEAN, "false"},
		{token.DOUBLE_RBRACKET, "]]"},
		{token.NEWLINE, `\n`},
		{token.EXEC, "exec"},
		{token.COLON, ":"},
		{token.NEWLINE, `\n`},
		{token.INDENT, "Virtual"},
		{token.STRING, "kubectl apply -f deploy/"},
		{token.NEWLINE, `\n`},
		{token.DEDENT, "Virtual"},
		{token.DEDENT, "Virtual"},
		{token.DEDENT, "Virtual"},
		{token.EOF, ""},
	}

	tokens, err := TokenizeAll(input)
	if err != nil {
		t.Fatalf("no se esperaba error léxico, se obtuvo: %v", err)
	}

	if len(tokens) != len(expected) {
		t.Fatalf("cantidad de tokens distinta: se esperaban %d, se obtuvieron %d\nTokens:\n%v", len(expected), len(tokens), tokens)
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ || tokens[i].Literal != exp.lit {
			t.Fatalf("token[%d] incorrecto: se esperaba (%s, %q), se obtuvo (%s, %q) en línea %d col %d",
				i, exp.typ, exp.lit, tokens[i].Type, tokens[i].Literal, tokens[i].Line, tokens[i].Column)
		}
	}
}

func TestCommentsBlankLinesAndTypographicQuotes(t *testing.T) {
	input := `# Comentario inicial

pipeline “ci”:
    # Comentario indentado
    stage “build”: # comentario al final
        image = “golang:1.24”
        when = [[ env == "prod" || force == true ]]
`
	tokens, err := TokenizeAll(input)
	if err != nil {
		t.Fatalf("error léxico inesperado: %v", err)
	}

	hasOr := false
	hasTrue := false
	for _, tok := range tokens {
		if tok.Type == token.OR {
			hasOr = true
		}
		if tok.Type == token.BOOLEAN && tok.Literal == "true" {
			hasTrue = true
		}
	}
	if !hasOr || !hasTrue {
		t.Fatalf("faltaron tokens esperados OR=%v TRUE=%v", hasOr, hasTrue)
	}
}

func TestLexicalErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name: "indentación inconsistente",
			input: "pipeline \"p\":\n    stage \"a\":\n  image = \"x\"\n",
		},
		{
			name:  "cadena sin cerrar",
			input: "pipeline \"p\n",
		},
		{
			name:  "operador incompleto &",
			input: "when = [[ a == b & c == d ]]\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := TokenizeAll(tc.input)
			if err == nil {
				t.Fatalf("se esperaba error léxico para %q, pero no ocurrió", tc.name)
			}
		})
	}
}
