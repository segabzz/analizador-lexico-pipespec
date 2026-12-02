package parser

import (
	"fmt"
	"strconv"

	"pipespec/internal/ast"
	"pipespec/internal/lexer"
	"pipespec/internal/token"
)

const (
	_ int = iota
	LOWEST
	OR_PREC     // ||
	AND_PREC    // &&
	EQUALS_PREC // == o !=
)

var precedences = map[token.TokenType]int{
	token.OR:  OR_PREC,
	token.AND: AND_PREC,
	token.EQ:  EQUALS_PREC,
	token.NEQ: EQUALS_PREC,
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// Parser implementa un analizador sintáctico descendente recursivo con soporte
// de Pratt Parsing para expresiones lógicas en guardas [[ ... ]].
type Parser struct {
	l         *lexer.Lexer
	curToken  token.Token
	peekToken token.Token
	errors    []string

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}

// New inicializa un nuevo Parser a partir de un Lexer.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)
	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.INTEGER, p.parseIntegerLiteral)
	p.registerPrefix(token.BOOLEAN, p.parseBooleanLiteral)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpression)

	p.infixParseFns = make(map[token.TokenType]infixParseFn)
	p.registerInfix(token.OR, p.parseInfixExpression)
	p.registerInfix(token.AND, p.parseInfixExpression)
	p.registerInfix(token.EQ, p.parseInfixExpression)
	p.registerInfix(token.NEQ, p.parseInfixExpression)

	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) registerPrefix(tokenType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

// Errors devuelve la lista de errores sintácticos (o léxicos) encontrados.
func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) addError(line, col int, msg string) {
	p.errors = append(p.errors, fmt.Sprintf("[Error Sintáctico] Línea %d, Col %d: %s", line, col, msg))
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
	if p.peekToken.Type == token.ILLEGAL {
		p.errors = append(p.errors, fmt.Sprintf("[Error Léxico] Línea %d, Col %d: %s",
			p.peekToken.Line, p.peekToken.Column, p.peekToken.Literal))
	}
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) peekError(expected token.TokenType) {
	got := formatTokenForError(p.peekToken)
	p.addError(p.peekToken.Line, p.peekToken.Column,
		fmt.Sprintf("se esperaba %s, se obtuvo %s", expected, got))
}

func formatTokenForError(tok token.Token) string {
	if tok.Type == token.EOF {
		return "EOF"
	}
	if tok.Type == token.NEWLINE || tok.Type == token.INDENT || tok.Type == token.DEDENT {
		return string(tok.Type)
	}
	return fmt.Sprintf("%s (%q)", tok.Type, tok.Literal)
}

func (p *Parser) peekPrecedence() int {
	if prec, ok := precedences[p.peekToken.Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if prec, ok := precedences[p.curToken.Type]; ok {
		return prec
	}
	return LOWEST
}

// ParseProgram analiza el flujo completo de tokens y construye el AST raíz.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		Pipelines: []*ast.PipelineDecl{},
	}

	if p.curToken.Type == token.ILLEGAL {
		p.errors = append(p.errors, fmt.Sprintf("[Error Léxico] Línea %d, Col %d: %s",
			p.curToken.Line, p.curToken.Column, p.curToken.Literal))
	}

	for !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.NEWLINE) {
			p.nextToken()
			continue
		}

		if p.curTokenIs(token.PIPELINE) {
			pl := p.parsePipelineDecl()
			if pl != nil {
				program.Pipelines = append(program.Pipelines, pl)
			}
			p.nextToken()
			continue
		}

		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("se esperaba declaración 'pipeline', se obtuvo %s", formatTokenForError(p.curToken)))
		p.nextToken()
	}

	return program
}

func (p *Parser) parsePipelineDecl() *ast.PipelineDecl {
	pl := &ast.PipelineDecl{
		Token:     p.curToken,
		Variables: []*ast.VarAssignStmt{},
		Stages:    []*ast.StageDecl{},
	}

	if !p.expectPeek(token.STRING) {
		p.recoverToTopLevel()
		return nil
	}
	pl.Name = &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(token.COLON) {
		p.recoverToTopLevel()
		return nil
	}

	if !p.expectPeek(token.NEWLINE) {
		p.recoverToTopLevel()
		return nil
	}

	if !p.expectPeek(token.INDENT) {
		p.recoverToTopLevel()
		return nil
	}

	p.nextToken() // avanzar al primer token dentro del pipeline

	for !p.curTokenIs(token.DEDENT) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.NEWLINE) {
			p.nextToken()
			continue
		}

		if p.curTokenIs(token.IDENT) {
			v := p.parseVarAssignStmt()
			if v != nil {
				pl.Variables = append(pl.Variables, v)
				if p.curTokenIs(token.NEWLINE) {
					p.nextToken()
				}
			}
			continue
		}

		if p.curTokenIs(token.STAGE) {
			st := p.parseStageDecl()
			if st != nil {
				pl.Stages = append(pl.Stages, st)
				if p.curTokenIs(token.DEDENT) {
					p.nextToken()
				}
			}
			continue
		}

		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("se esperaba declaración de variable o 'stage' dentro de pipeline, se obtuvo %s", formatTokenForError(p.curToken)))
		p.recoverLineInBlock()
	}

	if !p.curTokenIs(token.DEDENT) {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("se esperaba DEDENT al finalizar pipeline %q, se obtuvo %s", pl.Name.Value, formatTokenForError(p.curToken)))
		return pl
	}

	return pl
}

func (p *Parser) parseVarAssignStmt() *ast.VarAssignStmt {
	stmt := &ast.VarAssignStmt{
		Token: p.curToken,
		Name:  &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal},
	}

	if !p.expectPeek(token.ASSIGN) {
		p.recoverLineInBlock()
		return nil
	}

	p.nextToken()
	val := p.parseExpression(LOWEST)
	if val == nil {
		p.recoverLineInBlock()
		return nil
	}
	stmt.Value = val

	if !p.expectPeek(token.NEWLINE) {
		p.recoverLineInBlock()
		return nil
	}

	return stmt
}

func (p *Parser) parseStageDecl() *ast.StageDecl {
	st := &ast.StageDecl{
		Token:      p.curToken,
		Properties: []ast.Statement{},
	}

	if !p.expectPeek(token.STRING) {
		p.recoverStageHeaderError()
		return nil
	}
	st.Name = &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}

	if p.peekTokenIs(token.DEPENDS_ON) {
		p.nextToken() // consume depends_on
		if !p.expectPeek(token.LBRACKET) {
			p.recoverStageHeaderError()
			return nil
		}

		if !p.peekTokenIs(token.RBRACKET) {
			if !p.expectPeek(token.STRING) {
				p.recoverStageHeaderError()
				return nil
			}
			st.DependsOn = append(st.DependsOn, &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal})

			for p.peekTokenIs(token.COMMA) {
				p.nextToken() // consume ','
				if !p.expectPeek(token.STRING) {
					p.recoverStageHeaderError()
					return nil
				}
				st.DependsOn = append(st.DependsOn, &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal})
			}
		}

		if !p.expectPeek(token.RBRACKET) {
			p.recoverStageHeaderError()
			return nil
		}
	}

	if !p.expectPeek(token.COLON) {
		p.recoverStageHeaderError()
		return nil
	}

	if !p.expectPeek(token.NEWLINE) {
		p.recoverStageHeaderError()
		return nil
	}

	if !p.expectPeek(token.INDENT) {
		p.nextToken()
		return nil
	}

	p.nextToken() // avanzar a la primera propiedad de la etapa

	for !p.curTokenIs(token.DEDENT) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.NEWLINE) {
			p.nextToken()
			continue
		}

		prop := p.parseStageProperty()
		if prop != nil {
			st.Properties = append(st.Properties, prop)
			switch s := prop.(type) {
			case *ast.ImageStmt:
				if st.Image == nil {
					st.Image = s
				}
			case *ast.TimeoutStmt:
				if st.Timeout == nil {
					st.Timeout = s
				}
			case *ast.WhenStmt:
				if st.When == nil {
					st.When = s
				}
			case *ast.ExecBlock:
				if st.Exec == nil {
					st.Exec = s
				}
			}
			if p.curTokenIs(token.NEWLINE) || p.curTokenIs(token.DEDENT) {
				p.nextToken()
			}
		} else {
			p.recoverLineInBlock()
		}
	}

	if !p.curTokenIs(token.DEDENT) {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("se esperaba DEDENT al finalizar stage %q, se obtuvo %s", st.Name.Value, formatTokenForError(p.curToken)))
	}

	return st
}

func (p *Parser) parseStageProperty() ast.Statement {
	switch p.curToken.Type {
	case token.IMAGE:
		return p.parseImageStmt()
	case token.TIMEOUT:
		return p.parseTimeoutStmt()
	case token.WHEN:
		return p.parseWhenStmt()
	case token.EXEC:
		return p.parseExecBlock()
	default:
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("propiedad de etapa no válida: se esperaba 'image', 'timeout', 'when' o 'exec', se obtuvo %s", formatTokenForError(p.curToken)))
		return nil
	}
}

func (p *Parser) parseImageStmt() *ast.ImageStmt {
	stmt := &ast.ImageStmt{Token: p.curToken}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	if !p.expectPeek(token.STRING) {
		return nil
	}
	stmt.Value = &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}

	if !p.expectPeek(token.NEWLINE) {
		return nil
	}
	return stmt
}

func (p *Parser) parseTimeoutStmt() *ast.TimeoutStmt {
	stmt := &ast.TimeoutStmt{Token: p.curToken}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	if !p.expectPeek(token.INTEGER) {
		return nil
	}
	val, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("no se pudo convertir %q a entero: %v", p.curToken.Literal, err))
		return nil
	}
	stmt.Value = &ast.IntegerLiteral{Token: p.curToken, Value: val}

	if !p.expectPeek(token.NEWLINE) {
		return nil
	}
	return stmt
}

func (p *Parser) parseWhenStmt() *ast.WhenStmt {
	stmt := &ast.WhenStmt{Token: p.curToken}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	if !p.expectPeek(token.DOUBLE_LBRACKET) {
		return nil
	}

	guard := &ast.GuardExpression{Token: p.curToken}
	p.nextToken() // primer token de la expresión dentro de [[ ... ]]

	if p.curTokenIs(token.DOUBLE_RBRACKET) {
		p.addError(p.curToken.Line, p.curToken.Column, "la guarda 'when = [[ ... ]]' no puede estar vacía")
		return nil
	}

	expr := p.parseExpression(LOWEST)
	if expr == nil {
		return nil
	}
	guard.Expr = expr

	if !p.expectPeek(token.DOUBLE_RBRACKET) {
		return nil
	}
	stmt.Condition = guard

	if !p.expectPeek(token.NEWLINE) {
		return nil
	}
	return stmt
}

func (p *Parser) parseExecBlock() *ast.ExecBlock {
	block := &ast.ExecBlock{
		Token:    p.curToken,
		Commands: []*ast.StringLiteral{},
	}

	if !p.expectPeek(token.COLON) {
		return nil
	}
	if !p.expectPeek(token.NEWLINE) {
		return nil
	}
	if !p.expectPeek(token.INDENT) {
		return nil
	}

	p.nextToken() // primer comando dentro de exec

	for !p.curTokenIs(token.DEDENT) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.NEWLINE) {
			p.nextToken()
			continue
		}
		if !p.curTokenIs(token.STRING) {
			p.addError(p.curToken.Line, p.curToken.Column,
				fmt.Sprintf("se esperaba comando STRING dentro del bloque 'exec', se obtuvo %s", formatTokenForError(p.curToken)))
			p.recoverLineInBlock()
			continue
		}

		block.Commands = append(block.Commands, &ast.StringLiteral{
			Token: p.curToken,
			Value: p.curToken.Literal,
		})

		if !p.expectPeek(token.NEWLINE) {
			p.recoverLineInBlock()
			continue
		}
		p.nextToken()
	}

	if !p.curTokenIs(token.DEDENT) {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("se esperaba DEDENT al finalizar bloque 'exec', se obtuvo %s", formatTokenForError(p.curToken)))
		return nil
	}

	if len(block.Commands) == 0 {
		p.addError(block.Token.Line, block.Token.Column, "el bloque 'exec' debe contener al menos un comando")
		return nil
	}

	return block
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("no se encontró operador o expresión prefija válida para %s", formatTokenForError(p.curToken)))
		return nil
	}

	leftExp := prefix()
	if leftExp == nil {
		return nil
	}

	for !p.peekTokenIs(token.DOUBLE_RBRACKET) &&
		!p.peekTokenIs(token.NEWLINE) &&
		!p.peekTokenIs(token.EOF) &&
		precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
		if leftExp == nil {
			return nil
		}
	}

	return leftExp
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	val, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.addError(p.curToken.Line, p.curToken.Column,
			fmt.Sprintf("no se pudo interpretar %q como entero: %v", p.curToken.Literal, err))
		return nil
	}
	return &ast.IntegerLiteral{Token: p.curToken, Value: val}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{
		Token: p.curToken,
		Value: p.curToken.Literal == "true",
	}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if exp == nil {
		return nil
	}
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return exp
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expr := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}
	prec := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(prec)
	if expr.Right == nil {
		return nil
	}
	return expr
}

// recoverLineInBlock avanza hasta pasar el siguiente NEWLINE o quedar en DEDENT/EOF.
func (p *Parser) recoverLineInBlock() {
	for !p.curTokenIs(token.NEWLINE) && !p.curTokenIs(token.DEDENT) && !p.curTokenIs(token.EOF) {
		p.nextToken()
	}
	if p.curTokenIs(token.NEWLINE) {
		p.nextToken()
	}
}

func (p *Parser) recoverStageHeaderError() {
	for !p.curTokenIs(token.NEWLINE) && !p.curTokenIs(token.DEDENT) && !p.curTokenIs(token.EOF) {
		p.nextToken()
	}
	if p.curTokenIs(token.NEWLINE) {
		p.nextToken()
		// Si hubo un bloque indentado tras una cabecera rota, consumirlo hasta su DEDENT correspondiente
		if p.curTokenIs(token.INDENT) {
			depth := 1
			p.nextToken()
			for depth > 0 && !p.curTokenIs(token.EOF) {
				if p.curTokenIs(token.INDENT) {
					depth++
				} else if p.curTokenIs(token.DEDENT) {
					depth--
				}
				if depth > 0 {
					p.nextToken()
				}
			}
			if p.curTokenIs(token.DEDENT) {
				p.nextToken()
			}
		}
	}
}

func (p *Parser) recoverToTopLevel() {
	depth := 0
	for !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.INDENT) {
			depth++
		} else if p.curTokenIs(token.DEDENT) {
			if depth > 0 {
				depth--
			}
			if depth == 0 && p.peekTokenIs(token.PIPELINE) {
				return
			}
		} else if depth == 0 && p.peekTokenIs(token.PIPELINE) {
			return
		}
		p.nextToken()
	}
}
