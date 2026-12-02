package ast

import (
	"bytes"
	"fmt"
	"strings"

	"pipespec/internal/token"
)

// Node es la interfaz base para todos los nodos del Árbol Sintáctico Abstracto (AST).
type Node interface {
	TokenLiteral() string
	String() string
}

// Statement representa una sentencia o declaración estructural dentro de PipeSpec.
type Statement interface {
	Node
	statementNode()
}

// Expression representa una expresión evaluable dentro de las guardas condicionales [[ ... ]].
type Expression interface {
	Node
	expressionNode()
}

// Program representa la raíz del AST que agrupa todos los pipelines declarados.
type Program struct {
	Pipelines []*PipelineDecl `json:"pipelines"`
}

func (p *Program) TokenLiteral() string {
	if len(p.Pipelines) > 0 {
		return p.Pipelines[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out bytes.Buffer
	for i, pl := range p.Pipelines {
		if i > 0 {
			out.WriteString("\n")
		}
		out.WriteString(pl.String())
	}
	return out.String()
}

// PipelineDecl representa la declaración global de un pipeline: pipeline "<nombre>":
type PipelineDecl struct {
	Token     token.Token      `json:"token"`
	Name      *StringLiteral   `json:"name"`
	Variables []*VarAssignStmt `json:"variables,omitempty"`
	Stages    []*StageDecl     `json:"stages"`
}

func (p *PipelineDecl) statementNode()       {}
func (p *PipelineDecl) TokenLiteral() string { return p.Token.Literal }
func (p *PipelineDecl) String() string {
	var out bytes.Buffer
	out.WriteString(fmt.Sprintf("pipeline %s:\n", p.Name.String()))
	for _, v := range p.Variables {
		out.WriteString(v.String())
	}
	for _, st := range p.Stages {
		out.WriteString(st.String())
	}
	return out.String()
}

// VarAssignStmt representa una declaración y asignación de variable en el ámbito del pipeline.
type VarAssignStmt struct {
	Token token.Token `json:"token"`
	Name  *Identifier `json:"name"`
	Value Expression  `json:"value"`
}

func (v *VarAssignStmt) statementNode()       {}
func (v *VarAssignStmt) TokenLiteral() string { return v.Token.Literal }
func (v *VarAssignStmt) String() string {
	return fmt.Sprintf("    %s = %s\n", v.Name.String(), v.Value.String())
}

// StageDecl representa una etapa dentro de un pipeline y sus dependencias.
type StageDecl struct {
	Token      token.Token      `json:"token"`
	Name       *StringLiteral   `json:"name"`
	DependsOn  []*StringLiteral `json:"depends_on,omitempty"`
	Properties []Statement      `json:"properties"`

	// Referencias directas para acceso tipado rápido durante la validación.
	Image   *ImageStmt   `json:"-"`
	Timeout *TimeoutStmt `json:"-"`
	When    *WhenStmt    `json:"-"`
	Exec    *ExecBlock   `json:"-"`
}

func (s *StageDecl) statementNode()       {}
func (s *StageDecl) TokenLiteral() string { return s.Token.Literal }
func (s *StageDecl) String() string {
	var out bytes.Buffer
	out.WriteString(fmt.Sprintf("    stage %s", s.Name.String()))
	if len(s.DependsOn) > 0 {
		deps := make([]string, len(s.DependsOn))
		for i, d := range s.DependsOn {
			deps[i] = d.String()
		}
		out.WriteString(fmt.Sprintf(" depends_on [%s]", strings.Join(deps, ", ")))
	}
	out.WriteString(":\n")
	for _, prop := range s.Properties {
		out.WriteString(prop.String())
	}
	return out.String()
}

// ImageStmt representa la directiva: image = "<imagen>"
type ImageStmt struct {
	Token token.Token    `json:"token"`
	Value *StringLiteral `json:"value"`
}

func (i *ImageStmt) statementNode()       {}
func (i *ImageStmt) TokenLiteral() string { return i.Token.Literal }
func (i *ImageStmt) String() string {
	return fmt.Sprintf("        image = %s\n", i.Value.String())
}

// TimeoutStmt representa la directiva: timeout = <segundos>
type TimeoutStmt struct {
	Token token.Token     `json:"token"`
	Value *IntegerLiteral `json:"value"`
}

func (t *TimeoutStmt) statementNode()       {}
func (t *TimeoutStmt) TokenLiteral() string { return t.Token.Literal }
func (t *TimeoutStmt) String() string {
	return fmt.Sprintf("        timeout = %s\n", t.Value.String())
}

// WhenStmt representa la directiva condicional: when = [[ <expresión> ]]
type WhenStmt struct {
	Token     token.Token      `json:"token"`
	Condition *GuardExpression `json:"condition"`
}

func (w *WhenStmt) statementNode()       {}
func (w *WhenStmt) TokenLiteral() string { return w.Token.Literal }
func (w *WhenStmt) String() string {
	return fmt.Sprintf("        when = %s\n", w.Condition.String())
}

// ExecBlock representa el bloque de comandos: exec: "<cmd>" ...
type ExecBlock struct {
	Token    token.Token      `json:"token"`
	Commands []*StringLiteral `json:"commands"`
}

func (e *ExecBlock) statementNode()       {}
func (e *ExecBlock) TokenLiteral() string { return e.Token.Literal }
func (e *ExecBlock) String() string {
	var out bytes.Buffer
	out.WriteString("        exec:\n")
	for _, cmd := range e.Commands {
		out.WriteString(fmt.Sprintf("            %s\n", cmd.String()))
	}
	return out.String()
}

// GuardExpression envuelve la expresión booleana delimitada por [[ ... ]].
type GuardExpression struct {
	Token token.Token `json:"token"`
	Expr  Expression  `json:"expr"`
}

func (g *GuardExpression) expressionNode()      {}
func (g *GuardExpression) TokenLiteral() string { return g.Token.Literal }
func (g *GuardExpression) String() string {
	if g.Expr == nil {
		return "[[ ]]"
	}
	return fmt.Sprintf("[[ %s ]]", g.Expr.String())
}

// InfixExpression representa una operación binaria (==, !=, &&, ||).
type InfixExpression struct {
	Token    token.Token `json:"token"`
	Left     Expression  `json:"left"`
	Operator string      `json:"operator"`
	Right    Expression  `json:"right"`
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", ie.Left.String(), ie.Operator, ie.Right.String())
}

// Identifier representa una variable de entorno o contexto (ej. branch, dry_run).
type Identifier struct {
	Token token.Token `json:"token"`
	Value string      `json:"value"`
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) String() string       { return i.Value }

// StringLiteral representa un literal de cadena entrecomillada.
type StringLiteral struct {
	Token token.Token `json:"token"`
	Value string      `json:"value"`
}

func (s *StringLiteral) expressionNode()      {}
func (s *StringLiteral) TokenLiteral() string { return s.Token.Literal }
func (s *StringLiteral) String() string       { return fmt.Sprintf("%q", s.Value) }

// IntegerLiteral representa un literal numérico entero.
type IntegerLiteral struct {
	Token token.Token `json:"token"`
	Value int64       `json:"value"`
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return fmt.Sprintf("%d", il.Value) }

// BooleanLiteral representa un literal booleano (true o false).
type BooleanLiteral struct {
	Token token.Token `json:"token"`
	Value bool        `json:"value"`
}

func (b *BooleanLiteral) expressionNode()      {}
func (b *BooleanLiteral) TokenLiteral() string { return b.Token.Literal }
func (b *BooleanLiteral) String() string       { return fmt.Sprintf("%t", b.Value) }
