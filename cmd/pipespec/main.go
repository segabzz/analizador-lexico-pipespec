package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"pipespec/internal/ast"
	"pipespec/internal/lexer"
	"pipespec/internal/parser"
	"pipespec/internal/token"
	"pipespec/internal/validator"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(rawArgs []string) int {
	fs := flag.NewFlagSet("pipespec", flag.ContinueOnError)
	showTokens := fs.Bool("tokens", false, "Mostrar únicamente la tabla de símbolos léxicos reconocida")
	showAST := fs.Bool("ast", false, "Mostrar únicamente el Árbol Sintáctico Abstracto (AST)")
	jsonOut := fs.String("json", "", "Exportar el AST en formato JSON a la ruta indicada")
	dotOut := fs.String("dot", "", "Exportar el AST en formato Graphviz DOT a la ruta indicada")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: pipespec <archivo.pspec> [opciones]\n\nOpciones:\n")
		fs.PrintDefaults()
	}

	normalizedArgs := reorderFlagsFirst(rawArgs)
	if err := fs.Parse(normalizedArgs); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	args := fs.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: debes especificar la ruta de un archivo fuente PipeSpec (.pspec).")
		fs.Usage()
		return 2
	}

	inputPath := args[0]
	srcBytes, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al leer %q: %v\n", inputPath, err)
		return 1
	}
	source := string(srcBytes)

	// 1. Análisis Léxico
	tokens, lexErr := lexer.TokenizeAll(source)
	showAll := !*showTokens && !*showAST

	if showAll || *showTokens {
		printSymbolTable(tokens)
	}

	if lexErr != nil {
		fmt.Fprintln(os.Stderr, "\n=== ERRORES LÉXICOS ===")
		fmt.Fprintln(os.Stderr, lexErr.Error())
		return 1
	}

	// 2. Análisis Sintáctico (Parser + AST)
	p := parser.New(lexer.New(source))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		fmt.Fprintln(os.Stderr, "\n=== ERRORES SINTÁCTICOS ===")
		for _, e := range p.Errors() {
			fmt.Fprintln(os.Stderr, e)
		}
		return 1
	}

	if showAll || *showAST {
		fmt.Println("\n=== ÁRBOL SINTÁCTICO ABSTRACTO (AST) ===")
		fmt.Println(ast.RenderTree(prog))
	}

	// Exportación opcional a JSON / Graphviz DOT
	if *jsonOut != "" {
		jsonStr, err := ast.RenderJSON(prog)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error al serializar AST a JSON: %v\n", err)
			return 1
		}
		if err := os.WriteFile(*jsonOut, []byte(jsonStr+"\n"), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error al escribir archivo JSON %q: %v\n", *jsonOut, err)
			return 1
		}
		fmt.Printf("\n[OK] AST exportado en JSON a: %s\n", *jsonOut)
	}

	if *dotOut != "" {
		dotStr := ast.RenderDOT(prog)
		if err := os.WriteFile(*dotOut, []byte(dotStr), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error al escribir archivo DOT %q: %v\n", *dotOut, err)
			return 1
		}
		fmt.Printf("[OK] AST exportado en Graphviz DOT a: %s\n", *dotOut)
	}

	// 3. Validación Semántica y de Grafo de Dependencias (DAG)
	if showAll || *showAST {
		report := validator.Validate(prog)
		fmt.Println("\n=== VALIDACIÓN Y GRAFO DE DEPENDENCIAS (DAG) ===")
		if !report.IsValid() {
			for _, e := range report.Errors {
				fmt.Fprintln(os.Stderr, e)
			}
			return 1
		}
		for _, pl := range report.Pipelines {
			fmt.Printf("[OK] Pipeline %q válido (%d etapas, %d variables declaradas)\n", pl.Name, pl.StagesCount, len(pl.Symbols))
			fmt.Printf("     Orden topológico de ejecución: %s\n", strings.Join(pl.ExecutionOrder, " -> "))
			if len(pl.Symbols) > 0 {
				fmt.Println("     Tabla de Símbolos (variables declaradas):")
				for _, sym := range pl.Symbols {
					fmt.Printf("       - %-14s %-8s = %-12s (L%d)\n", sym.Name, sym.Type, sym.Value, sym.Line)
				}
			}
		}
	}

	return 0
}

// reorderFlagsFirst permite pasar flags antes o después del archivo posicional.
func reorderFlagsFirst(args []string) []string {
	var flags []string
	var positionals []string

	valueFlags := map[string]bool{
		"-json":  true,
		"--json": true,
		"-dot":   true,
		"--dot":  true,
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if valueFlags[arg] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			positionals = append(positionals, arg)
		}
	}

	return append(flags, positionals...)
}

func printSymbolTable(tokens []token.Token) {
	fmt.Println("=== CATÁLOGO DE TOKENS RECONOCIDOS ===")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "#\tCATEGORÍA LÉXICA\tTOKEN\tLEXEMA\tPOS (L:C)\tDESCRIPCIÓN SINTÁCTICA")
	fmt.Fprintln(w, "---\t-------------------\t----------------\t------------------------\t---------\t-------------------------------------------------------")

	for i, tok := range tokens {
		if tok.Type == token.EOF {
			continue
		}
		lexeme := tok.Literal
		if tok.Type == token.STRING {
			lexeme = fmt.Sprintf("%q", tok.Literal)
		}
		if len(lexeme) > 24 {
			lexeme = lexeme[:21] + "..."
		}
		pos := fmt.Sprintf("%d:%d", tok.Line, tok.Column)
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
			i+1, tok.Category(), tok.Type, lexeme, pos, tok.Description())
	}
	w.Flush()
}
