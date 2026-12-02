package ast

import (
	"encoding/json"
	"fmt"
	"strings"
)

type treeNode struct {
	label    string
	children []*treeNode
}

// RenderTree genera una representación visual jerárquica del AST para consola
// utilizando conectores Unicode (├──, └──, │).
func RenderTree(prog *Program) string {
	if prog == nil {
		return "<nil>"
	}
	root := buildProgramTree(prog)
	var sb strings.Builder
	sb.WriteString(root.label)
	sb.WriteByte('\n')
	for i, child := range root.children {
		renderTreeNode(&sb, child, "", i == len(root.children)-1)
	}
	return strings.TrimRight(sb.String(), "\n")
}

func renderTreeNode(sb *strings.Builder, node *treeNode, prefix string, isLast bool) {
	connector := "├── "
	nextPrefix := prefix + "│   "
	if isLast {
		connector = "└── "
		nextPrefix = prefix + "    "
	}
	sb.WriteString(prefix)
	sb.WriteString(connector)
	sb.WriteString(node.label)
	sb.WriteByte('\n')

	for i, child := range node.children {
		renderTreeNode(sb, child, nextPrefix, i == len(node.children)-1)
	}
}

func buildProgramTree(prog *Program) *treeNode {
	root := &treeNode{label: "Program"}
	for _, pl := range prog.Pipelines {
		root.children = append(root.children, buildPipelineTree(pl))
	}
	return root
}

func buildPipelineTree(pl *PipelineDecl) *treeNode {
	name := ""
	if pl.Name != nil {
		name = pl.Name.Value
	}
	node := &treeNode{
		label: fmt.Sprintf("PipelineDecl %q (L%d:C%d)", name, pl.Token.Line, pl.Token.Column),
	}
	for _, v := range pl.Variables {
		valStr := ""
		if v.Value != nil {
			valStr = v.Value.String()
		}
		varName := ""
		if v.Name != nil {
			varName = v.Name.Value
		}
		node.children = append(node.children, &treeNode{
			label: fmt.Sprintf("VarAssignStmt %s = %s (L%d:C%d)", varName, valStr, v.Token.Line, v.Token.Column),
		})
	}
	for _, st := range pl.Stages {
		node.children = append(node.children, buildStageTree(st))
	}
	return node
}

func buildStageTree(st *StageDecl) *treeNode {
	name := ""
	if st.Name != nil {
		name = st.Name.Value
	}
	node := &treeNode{
		label: fmt.Sprintf("StageDecl %q (L%d:C%d)", name, st.Token.Line, st.Token.Column),
	}
	if len(st.DependsOn) > 0 {
		deps := make([]string, len(st.DependsOn))
		for i, d := range st.DependsOn {
			deps[i] = fmt.Sprintf("%q", d.Value)
		}
		node.children = append(node.children, &treeNode{
			label: fmt.Sprintf("DependsOn [%s]", strings.Join(deps, ", ")),
		})
	}
	for _, prop := range st.Properties {
		node.children = append(node.children, buildStatementTree(prop))
	}
	return node
}

func buildStatementTree(stmt Statement) *treeNode {
	switch s := stmt.(type) {
	case *ImageStmt:
		val := ""
		if s.Value != nil {
			val = s.Value.Value
		}
		return &treeNode{
			label: fmt.Sprintf("ImageStmt = %q (L%d:C%d)", val, s.Token.Line, s.Token.Column),
		}
	case *TimeoutStmt:
		var val int64
		if s.Value != nil {
			val = s.Value.Value
		}
		return &treeNode{
			label: fmt.Sprintf("TimeoutStmt = %d (L%d:C%d)", val, s.Token.Line, s.Token.Column),
		}
	case *WhenStmt:
		n := &treeNode{
			label: fmt.Sprintf("WhenStmt (L%d:C%d)", s.Token.Line, s.Token.Column),
		}
		if s.Condition != nil {
			guard := &treeNode{
				label: fmt.Sprintf("GuardExpression [[ ... ]] (L%d:C%d)", s.Condition.Token.Line, s.Condition.Token.Column),
			}
			if s.Condition.Expr != nil {
				guard.children = append(guard.children, buildExprTree(s.Condition.Expr))
			}
			n.children = append(n.children, guard)
		}
		return n
	case *ExecBlock:
		n := &treeNode{
			label: fmt.Sprintf("ExecBlock (L%d:C%d)", s.Token.Line, s.Token.Column),
		}
		for _, cmd := range s.Commands {
			n.children = append(n.children, &treeNode{
				label: fmt.Sprintf("Command %q (L%d:C%d)", cmd.Value, cmd.Token.Line, cmd.Token.Column),
			})
		}
		return n
	default:
		return &treeNode{label: fmt.Sprintf("Statement(%T)", stmt)}
	}
}

func buildExprTree(expr Expression) *treeNode {
	switch e := expr.(type) {
	case *InfixExpression:
		n := &treeNode{
			label: fmt.Sprintf("InfixExpression (%s) (L%d:C%d)", e.Operator, e.Token.Line, e.Token.Column),
		}
		if e.Left != nil {
			n.children = append(n.children, buildExprTree(e.Left))
		}
		if e.Right != nil {
			n.children = append(n.children, buildExprTree(e.Right))
		}
		return n
	case *Identifier:
		return &treeNode{
			label: fmt.Sprintf("Identifier (%s) (L%d:C%d)", e.Value, e.Token.Line, e.Token.Column),
		}
	case *StringLiteral:
		return &treeNode{
			label: fmt.Sprintf("StringLiteral (%q) (L%d:C%d)", e.Value, e.Token.Line, e.Token.Column),
		}
	case *IntegerLiteral:
		return &treeNode{
			label: fmt.Sprintf("IntegerLiteral (%d) (L%d:C%d)", e.Value, e.Token.Line, e.Token.Column),
		}
	case *BooleanLiteral:
		return &treeNode{
			label: fmt.Sprintf("BooleanLiteral (%t) (L%d:C%d)", e.Value, e.Token.Line, e.Token.Column),
		}
	default:
		return &treeNode{label: fmt.Sprintf("Expression(%T)", expr)}
	}
}

// RenderJSON serializa el AST completo a JSON legible con etiquetas de tipo de nodo.
func RenderJSON(prog *Program) (string, error) {
	if prog == nil {
		return "null", nil
	}
	data := programToMap(prog)
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func programToMap(prog *Program) map[string]any {
	pipelines := make([]map[string]any, 0, len(prog.Pipelines))
	for _, pl := range prog.Pipelines {
		pipelines = append(pipelines, pipelineToMap(pl))
	}
	return map[string]any{
		"kind":      "Program",
		"pipelines": pipelines,
	}
}

func pipelineToMap(pl *PipelineDecl) map[string]any {
	vars := make([]map[string]any, 0, len(pl.Variables))
	for _, v := range pl.Variables {
		varName := ""
		if v.Name != nil {
			varName = v.Name.Value
		}
		vars = append(vars, map[string]any{
			"kind":   "VarAssignStmt",
			"name":   varName,
			"line":   v.Token.Line,
			"column": v.Token.Column,
			"value":  exprToMap(v.Value),
		})
	}
	stages := make([]map[string]any, 0, len(pl.Stages))
	for _, st := range pl.Stages {
		stages = append(stages, stageToMap(st))
	}
	name := ""
	if pl.Name != nil {
		name = pl.Name.Value
	}
	return map[string]any{
		"kind":      "PipelineDecl",
		"name":      name,
		"line":      pl.Token.Line,
		"column":    pl.Token.Column,
		"variables": vars,
		"stages":    stages,
	}
}

func stageToMap(st *StageDecl) map[string]any {
	deps := make([]string, 0, len(st.DependsOn))
	for _, d := range st.DependsOn {
		deps = append(deps, d.Value)
	}
	props := make([]map[string]any, 0, len(st.Properties))
	for _, p := range st.Properties {
		props = append(props, stmtToMap(p))
	}
	name := ""
	if st.Name != nil {
		name = st.Name.Value
	}
	return map[string]any{
		"kind":       "StageDecl",
		"name":       name,
		"line":       st.Token.Line,
		"column":     st.Token.Column,
		"depends_on": deps,
		"properties": props,
	}
}

func stmtToMap(stmt Statement) map[string]any {
	switch s := stmt.(type) {
	case *ImageStmt:
		val := ""
		if s.Value != nil {
			val = s.Value.Value
		}
		return map[string]any{
			"kind":   "ImageStmt",
			"value":  val,
			"line":   s.Token.Line,
			"column": s.Token.Column,
		}
	case *TimeoutStmt:
		var val int64
		if s.Value != nil {
			val = s.Value.Value
		}
		return map[string]any{
			"kind":   "TimeoutStmt",
			"value":  val,
			"line":   s.Token.Line,
			"column": s.Token.Column,
		}
	case *WhenStmt:
		var cond map[string]any
		if s.Condition != nil {
			cond = map[string]any{
				"kind":   "GuardExpression",
				"line":   s.Condition.Token.Line,
				"column": s.Condition.Token.Column,
				"expr":   exprToMap(s.Condition.Expr),
			}
		}
		return map[string]any{
			"kind":      "WhenStmt",
			"line":      s.Token.Line,
			"column":    s.Token.Column,
			"condition": cond,
		}
	case *ExecBlock:
		cmds := make([]string, 0, len(s.Commands))
		for _, c := range s.Commands {
			cmds = append(cmds, c.Value)
		}
		return map[string]any{
			"kind":     "ExecBlock",
			"line":     s.Token.Line,
			"column":   s.Token.Column,
			"commands": cmds,
		}
	default:
		return map[string]any{"kind": "Unknown"}
	}
}

func exprToMap(expr Expression) map[string]any {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *InfixExpression:
		return map[string]any{
			"kind":     "InfixExpression",
			"operator": e.Operator,
			"line":     e.Token.Line,
			"column":   e.Token.Column,
			"left":     exprToMap(e.Left),
			"right":    exprToMap(e.Right),
		}
	case *Identifier:
		return map[string]any{
			"kind":   "Identifier",
			"value":  e.Value,
			"line":   e.Token.Line,
			"column": e.Token.Column,
		}
	case *StringLiteral:
		return map[string]any{
			"kind":   "StringLiteral",
			"value":  e.Value,
			"line":   e.Token.Line,
			"column": e.Token.Column,
		}
	case *IntegerLiteral:
		return map[string]any{
			"kind":   "IntegerLiteral",
			"value":  e.Value,
			"line":   e.Token.Line,
			"column": e.Token.Column,
		}
	case *BooleanLiteral:
		return map[string]any{
			"kind":   "BooleanLiteral",
			"value":  e.Value,
			"line":   e.Token.Line,
			"column": e.Token.Column,
		}
	default:
		return map[string]any{"kind": "Unknown"}
	}
}

// RenderDOT exporta el AST en formato Graphviz DOT para visualización gráfica.
func RenderDOT(prog *Program) string {
	var sb strings.Builder
	sb.WriteString("digraph PipeSpecAST {\n")
	sb.WriteString("  rankdir=TB;\n")
	sb.WriteString("  node [shape=box, style=\"rounded,filled\", fontname=\"Consolas\", fontsize=10, fillcolor=\"#F8FAFC\", color=\"#334155\"];\n")
	sb.WriteString("  edge [color=\"#64748B\"];\n\n")

	if prog != nil {
		counter := 0
		root := buildProgramTree(prog)
		emitDOT(&sb, root, &counter)
	}

	sb.WriteString("}\n")
	return sb.String()
}

func emitDOT(sb *strings.Builder, node *treeNode, counter *int) int {
	id := *counter
	*counter++

	fill := "#F8FAFC"
	switch {
	case strings.HasPrefix(node.label, "Program"):
		fill = "#DBEAFE"
	case strings.HasPrefix(node.label, "PipelineDecl"):
		fill = "#E0E7FF"
	case strings.HasPrefix(node.label, "VarAssignStmt"):
		fill = "#EDE9FE"
	case strings.HasPrefix(node.label, "StageDecl"):
		fill = "#DCFCE7"
	case strings.HasPrefix(node.label, "WhenStmt"), strings.HasPrefix(node.label, "GuardExpression"), strings.HasPrefix(node.label, "InfixExpression"):
		fill = "#FEF3C7"
	case strings.HasPrefix(node.label, "ExecBlock"), strings.HasPrefix(node.label, "Command"):
		fill = "#FCE7F3"
	}

	sb.WriteString(fmt.Sprintf("  n%d [label=%q, fillcolor=%q];\n", id, node.label, fill))
	for _, child := range node.children {
		childID := emitDOT(sb, child, counter)
		sb.WriteString(fmt.Sprintf("  n%d -> n%d;\n", id, childID))
	}
	return id
}
