package validator

import (
	"fmt"
	"strings"

	"pipespec/internal/ast"
)

const (
	stateUnvisited = 0
	stateVisiting  = 1
	stateVisited   = 2
)

// SymbolEntry representa una variable declarada en la tabla de símbolos de un pipeline.
type SymbolEntry struct {
	Name  string
	Type  string
	Value string
	Line  int
}

// PipelineSummary resume el resultado del análisis estático y orden topológico de un pipeline.
type PipelineSummary struct {
	Name           string
	StagesCount    int
	Symbols        []SymbolEntry
	ExecutionOrder []string
}

// Report contiene el resultado completo de la validación semántica y del grafo de dependencias.
type Report struct {
	Pipelines []PipelineSummary
	Errors    []string
}

// IsValid indica si no se encontraron errores durante la validación.
func (r *Report) IsValid() bool {
	return len(r.Errors) == 0
}

// Validate verifica las reglas semánticas y el Grafo Acíclico Dirigido (DAG) de todos los pipelines del AST.
func Validate(prog *ast.Program) *Report {
	report := &Report{
		Pipelines: []PipelineSummary{},
		Errors:    []string{},
	}

	if prog == nil || len(prog.Pipelines) == 0 {
		report.Errors = append(report.Errors, "[Error Semántico] El programa no contiene declaraciones 'pipeline'.")
		return report
	}

	seenPipelines := make(map[string]bool)

	for _, pl := range prog.Pipelines {
		plName := ""
		if pl.Name != nil {
			plName = pl.Name.Value
		}

		if seenPipelines[plName] {
			report.Errors = append(report.Errors, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: pipeline duplicado %q.",
				pl.Token.Line, pl.Token.Column, plName,
			))
		}
		seenPipelines[plName] = true

		summary, errs := validatePipeline(pl)
		report.Pipelines = append(report.Pipelines, summary)
		report.Errors = append(report.Errors, errs...)
	}

	return report
}

func validatePipeline(pl *ast.PipelineDecl) (PipelineSummary, []string) {
	plName := ""
	if pl.Name != nil {
		plName = pl.Name.Value
	}

	summary := PipelineSummary{
		Name:        plName,
		StagesCount: len(pl.Stages),
		Symbols:     []SymbolEntry{},
	}
	var errs []string

	// Registrar y validar declaraciones de variables (Tabla de Símbolos).
	seenVars := make(map[string]bool)
	for _, v := range pl.Variables {
		if v.Name == nil {
			continue
		}
		varName := v.Name.Value
		if seenVars[varName] {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: variable redeclarada %q en el pipeline %q.",
				v.Token.Line, v.Token.Column, varName, plName,
			))
			continue
		}
		seenVars[varName] = true
		valType, valStr := describeExprValue(v.Value)
		summary.Symbols = append(summary.Symbols, SymbolEntry{
			Name:  varName,
			Type:  valType,
			Value: valStr,
			Line:  v.Token.Line,
		})
	}

	if len(pl.Stages) == 0 {
		errs = append(errs, fmt.Sprintf(
			"[Error Semántico] Línea %d, Col %d: el pipeline %q no define ninguna etapa (stage).",
			pl.Token.Line, pl.Token.Column, plName,
		))
		return summary, errs
	}

	stageMap := make(map[string]*ast.StageDecl, len(pl.Stages))
	stageOrder := make([]string, 0, len(pl.Stages))

	for _, st := range pl.Stages {
		stName := ""
		if st.Name != nil {
			stName = st.Name.Value
		}

		if _, exists := stageMap[stName]; exists {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: etapa duplicada %q en el pipeline %q.",
				st.Token.Line, st.Token.Column, stName, plName,
			))
		} else {
			stageMap[stName] = st
			stageOrder = append(stageOrder, stName)
		}

		// Validar propiedades obligatorias, duplicadas y restricciones de valor.
		var imgCount, timeoutCount, whenCount, execCount int
		for _, prop := range st.Properties {
			switch p := prop.(type) {
			case *ast.ImageStmt:
				imgCount++
				if p.Value == nil || strings.TrimSpace(p.Value.Value) == "" {
					errs = append(errs, fmt.Sprintf(
						"[Error Semántico] Línea %d, Col %d: la propiedad 'image' en la etapa %q no puede estar vacía.",
						p.Token.Line, p.Token.Column, stName,
					))
				}
			case *ast.TimeoutStmt:
				timeoutCount++
				if p.Value != nil && p.Value.Value <= 0 {
					errs = append(errs, fmt.Sprintf(
						"[Error Semántico] Línea %d, Col %d: 'timeout' en la etapa %q debe ser mayor a 0 (se obtuvo %d).",
						p.Token.Line, p.Token.Column, stName, p.Value.Value,
					))
				}
			case *ast.WhenStmt:
				whenCount++
			case *ast.ExecBlock:
				execCount++
				if len(p.Commands) == 0 {
					errs = append(errs, fmt.Sprintf(
						"[Error Semántico] Línea %d, Col %d: el bloque 'exec' en la etapa %q debe tener al menos un comando.",
						p.Token.Line, p.Token.Column, stName,
					))
				}
			}
		}

		if imgCount == 0 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q debe definir obligatoriamente la propiedad 'image'.",
				st.Token.Line, st.Token.Column, stName,
			))
		} else if imgCount > 1 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q declara 'image' múltiples veces.",
				st.Token.Line, st.Token.Column, stName,
			))
		}

		if execCount == 0 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q debe definir obligatoriamente un bloque 'exec'.",
				st.Token.Line, st.Token.Column, stName,
			))
		} else if execCount > 1 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q declara 'exec' múltiples veces.",
				st.Token.Line, st.Token.Column, stName,
			))
		}

		if timeoutCount > 1 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q declara 'timeout' múltiples veces.",
				st.Token.Line, st.Token.Column, stName,
			))
		}
		if whenCount > 1 {
			errs = append(errs, fmt.Sprintf(
				"[Error Semántico] Línea %d, Col %d: la etapa %q declara 'when' múltiples veces.",
				st.Token.Line, st.Token.Column, stName,
			))
		}
	}

	// Validar existencia de dependencias en depends_on.
	for _, st := range pl.Stages {
		stName := st.Name.Value
		seenDeps := make(map[string]bool)
		for _, dep := range st.DependsOn {
			if _, ok := stageMap[dep.Value]; !ok {
				errs = append(errs, fmt.Sprintf(
					"[Error de Dependencia] Línea %d, Col %d: la etapa %q depende de %q, que no existe en el pipeline %q.",
					dep.Token.Line, dep.Token.Column, stName, dep.Value, plName,
				))
			}
			if seenDeps[dep.Value] {
				errs = append(errs, fmt.Sprintf(
					"[Error de Dependencia] Línea %d, Col %d: dependencia duplicada %q en la etapa %q.",
					dep.Token.Line, dep.Token.Column, dep.Value, stName,
				))
			}
			seenDeps[dep.Value] = true
		}
	}

	// Detección de ciclos con DFS de 3 estados y cálculo de orden topológico.
	state := make(map[string]int, len(stageMap))
	var stack []string
	var topoOrder []string
	reportedCycles := make(map[string]bool)

	var dfs func(name string)
	dfs = func(name string) {
		state[name] = stateVisiting
		stack = append(stack, name)

		st := stageMap[name]
		for _, depNode := range st.DependsOn {
			dep := depNode.Value
			if _, exists := stageMap[dep]; !exists {
				continue
			}

			switch state[dep] {
			case stateVisiting:
				cyclePath := extractCyclePath(stack, dep)
				if !reportedCycles[cyclePath] {
					reportedCycles[cyclePath] = true
					errs = append(errs, fmt.Sprintf(
						"[Error de Dependencia] Línea %d, Col %d: se detectó un ciclo de dependencias en el pipeline %q: %s.",
						depNode.Token.Line, depNode.Token.Column, plName, cyclePath,
					))
				}
			case stateUnvisited:
				dfs(dep)
			}
		}

		stack = stack[:len(stack)-1]
		state[name] = stateVisited
		topoOrder = append(topoOrder, name)
	}

	for _, name := range stageOrder {
		if state[name] == stateUnvisited {
			dfs(name)
		}
	}

	if len(reportedCycles) == 0 && len(errs) == 0 {
		summary.ExecutionOrder = topoOrder
	}

	return summary, errs
}

func extractCyclePath(stack []string, target string) string {
	startIdx := 0
	for i, s := range stack {
		if s == target {
			startIdx = i
			break
		}
	}
	cycle := append([]string{}, stack[startIdx:]...)
	cycle = append(cycle, target)
	return strings.Join(cycle, " -> ")
}

func describeExprValue(expr ast.Expression) (string, string) {
	if expr == nil {
		return "UNKNOWN", ""
	}
	switch e := expr.(type) {
	case *ast.StringLiteral:
		return "STRING", e.String()
	case *ast.IntegerLiteral:
		return "INTEGER", e.String()
	case *ast.BooleanLiteral:
		return "BOOLEAN", e.String()
	case *ast.Identifier:
		return "IDENT", e.String()
	default:
		return "EXPRESSION", expr.String()
	}
}
