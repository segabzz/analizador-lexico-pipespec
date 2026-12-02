package lexer

import (
	"fmt"
	"strings"
	"unicode"

	"pipespec/internal/token"
)

// Lexer realiza el análisis léxico de código fuente PipeSpec, incluyendo
// el control de pila de indentación para tokens virtuales INDENT y DEDENT.
type Lexer struct {
	runes         []rune
	pos           int
	line          int
	col           int
	indentStack   []int
	atLineStart   bool
	lineHasTokens bool
	queue         []token.Token
	eofQueued     bool
}

// New crea una nueva instancia de Lexer para el código fuente proporcionado.
func New(input string) *Lexer {
	return &Lexer{
		runes:       []rune(input),
		pos:         0,
		line:        1,
		col:         1,
		indentStack: []int{0},
		atLineStart: true,
	}
}

// TokenizeAll procesa todo el código fuente y devuelve la lista completa de tokens hasta EOF.
// Si existen tokens ILLEGAL, devuelve un error descriptivo junto con los tokens obtenidos.
func TokenizeAll(input string) ([]token.Token, error) {
	l := New(input)
	var tokens []token.Token
	var errs []string

	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.ILLEGAL {
			errs = append(errs, fmt.Sprintf("[Error Léxico] Línea %d, Col %d: %s", tok.Line, tok.Column, tok.Literal))
		}
		if tok.Type == token.EOF {
			break
		}
	}

	if len(errs) > 0 {
		return tokens, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return tokens, nil
}

// NextToken devuelve el siguiente token del flujo de entrada.
func (l *Lexer) NextToken() token.Token {
	for {
		if len(l.queue) > 0 {
			return l.popQueue()
		}

		if l.eofQueued {
			return token.Token{Type: token.EOF, Literal: "", Line: l.line, Column: l.col}
		}

		if l.atLineStart {
			l.handleLineStart()
			if len(l.queue) > 0 {
				return l.popQueue()
			}
			if l.eofQueued {
				continue
			}
		}

		l.skipInlineWhitespaceAndComments()

		ch := l.peek()
		if ch == 0 {
			l.enqueueEOF()
			return l.popQueue()
		}

		if ch == '\n' {
			tokLine, tokCol := l.line, l.col
			l.advance() // consume '\n'
			l.line++
			l.col = 1
			l.atLineStart = true
			if l.lineHasTokens {
				l.lineHasTokens = false
				return token.Token{Type: token.NEWLINE, Literal: `\n`, Line: tokLine, Column: tokCol}
			}
			continue
		}

		l.lineHasTokens = true
		return l.readToken()
	}
}

func (l *Lexer) popQueue() token.Token {
	tok := l.queue[0]
	l.queue = l.queue[1:]
	return tok
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.runes) {
		return 0
	}
	return l.runes[l.pos]
}

func (l *Lexer) peekNext() rune {
	if l.pos+1 >= len(l.runes) {
		return 0
	}
	return l.runes[l.pos+1]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.runes) {
		return 0
	}
	ch := l.runes[l.pos]
	l.pos++
	l.col++
	return ch
}

func (l *Lexer) handleLineStart() {
	for {
		indent := 0
		for {
			ch := l.peek()
			if ch == ' ' {
				indent++
				l.advance()
			} else if ch == '\t' {
				indent += 4
				l.advance()
			} else {
				break
			}
		}

		ch := l.peek()
		if ch == '\r' {
			l.advance()
			if l.peek() == '\n' {
				l.advance()
			}
			l.line++
			l.col = 1
			continue
		}
		if ch == '\n' {
			l.advance()
			l.line++
			l.col = 1
			continue
		}
		if ch == '#' {
			for l.peek() != 0 && l.peek() != '\n' {
				l.advance()
			}
			if l.peek() == '\n' {
				l.advance()
				l.line++
				l.col = 1
				continue
			}
			// Comentario al final del archivo sin salto de línea
			l.atLineStart = false
			l.enqueueEOF()
			return
		}
		if ch == 0 {
			l.atLineStart = false
			l.enqueueEOF()
			return
		}

		// Línea con contenido real
		l.atLineStart = false
		top := l.indentStack[len(l.indentStack)-1]
		if indent > top {
			l.indentStack = append(l.indentStack, indent)
			l.queue = append(l.queue, token.Token{
				Type:    token.INDENT,
				Literal: "Virtual",
				Line:    l.line,
				Column:  1,
			})
		} else if indent < top {
			for len(l.indentStack) > 1 && indent < l.indentStack[len(l.indentStack)-1] {
				l.indentStack = l.indentStack[:len(l.indentStack)-1]
				l.queue = append(l.queue, token.Token{
					Type:    token.DEDENT,
					Literal: "Virtual",
					Line:    l.line,
					Column:  1,
				})
			}
			if l.indentStack[len(l.indentStack)-1] != indent {
				l.queue = append(l.queue, token.Token{
					Type:    token.ILLEGAL,
					Literal: fmt.Sprintf("indentación inconsistente: nivel %d no coincide con ningún bloque previo", indent),
					Line:    l.line,
					Column:  1,
				})
			}
		}
		return
	}
}

func (l *Lexer) skipInlineWhitespaceAndComments() {
	for {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
			continue
		}
		if ch == '#' {
			for l.peek() != 0 && l.peek() != '\n' {
				l.advance()
			}
			return
		}
		return
	}
}

func (l *Lexer) enqueueEOF() {
	if l.eofQueued {
		return
	}
	if l.lineHasTokens {
		l.lineHasTokens = false
		l.queue = append(l.queue, token.Token{
			Type:    token.NEWLINE,
			Literal: `\n`,
			Line:    l.line,
			Column:  l.col,
		})
	}
	for len(l.indentStack) > 1 {
		l.indentStack = l.indentStack[:len(l.indentStack)-1]
		l.queue = append(l.queue, token.Token{
			Type:    token.DEDENT,
			Literal: "Virtual",
			Line:    l.line,
			Column:  l.col,
		})
	}
	l.queue = append(l.queue, token.Token{
		Type:    token.EOF,
		Literal: "",
		Line:    l.line,
		Column:  l.col,
	})
	l.eofQueued = true
}

func (l *Lexer) readToken() token.Token {
	tokLine, tokCol := l.line, l.col
	ch := l.peek()

	switch ch {
	case '=':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.EQ, Literal: "==", Line: tokLine, Column: tokCol}
		}
		return token.Token{Type: token.ASSIGN, Literal: "=", Line: tokLine, Column: tokCol}

	case '!':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.NEQ, Literal: "!=", Line: tokLine, Column: tokCol}
		}
		return token.Token{
			Type:    token.ILLEGAL,
			Literal: fmt.Sprintf("carácter inesperado '!' (¿quiso decir '!='?)"),
			Line:    tokLine,
			Column:  tokCol,
		}

	case '&':
		l.advance()
		if l.peek() == '&' {
			l.advance()
			return token.Token{Type: token.AND, Literal: "&&", Line: tokLine, Column: tokCol}
		}
		return token.Token{
			Type:    token.ILLEGAL,
			Literal: "operador incompleto '&' (se esperaba '&&')",
			Line:    tokLine,
			Column:  tokCol,
		}

	case '|':
		l.advance()
		if l.peek() == '|' {
			l.advance()
			return token.Token{Type: token.OR, Literal: "||", Line: tokLine, Column: tokCol}
		}
		return token.Token{
			Type:    token.ILLEGAL,
			Literal: "operador incompleto '|' (se esperaba '||')",
			Line:    tokLine,
			Column:  tokCol,
		}

	case ':':
		l.advance()
		return token.Token{Type: token.COLON, Literal: ":", Line: tokLine, Column: tokCol}

	case ',':
		l.advance()
		return token.Token{Type: token.COMMA, Literal: ",", Line: tokLine, Column: tokCol}

	case '(':
		l.advance()
		return token.Token{Type: token.LPAREN, Literal: "(", Line: tokLine, Column: tokCol}

	case ')':
		l.advance()
		return token.Token{Type: token.RPAREN, Literal: ")", Line: tokLine, Column: tokCol}

	case '[':
		l.advance()
		if l.peek() == '[' {
			l.advance()
			return token.Token{Type: token.DOUBLE_LBRACKET, Literal: "[[", Line: tokLine, Column: tokCol}
		}
		return token.Token{Type: token.LBRACKET, Literal: "[", Line: tokLine, Column: tokCol}

	case ']':
		l.advance()
		if l.peek() == ']' {
			l.advance()
			return token.Token{Type: token.DOUBLE_RBRACKET, Literal: "]]", Line: tokLine, Column: tokCol}
		}
		return token.Token{Type: token.RBRACKET, Literal: "]", Line: tokLine, Column: tokCol}

	case '"', '\u201c':
		return l.readString(tokLine, tokCol)
	}

	if isDigit(ch) {
		return l.readNumber(tokLine, tokCol)
	}

	if isIdentStart(ch) {
		lit := l.readIdentifier()
		tokType := token.LookupIdent(lit)
		return token.Token{Type: tokType, Literal: lit, Line: tokLine, Column: tokCol}
	}

	l.advance()
	return token.Token{
		Type:    token.ILLEGAL,
		Literal: fmt.Sprintf("carácter no reconocido %q", ch),
		Line:    tokLine,
		Column:  tokCol,
	}
}

func (l *Lexer) readString(tokLine, tokCol int) token.Token {
	openQuote := l.advance()
	var sb strings.Builder

	for {
		ch := l.peek()
		if ch == 0 || ch == '\n' || ch == '\r' {
			return token.Token{
				Type:    token.ILLEGAL,
				Literal: "cadena de texto sin cerrar antes del fin de línea",
				Line:    tokLine,
				Column:  tokCol,
			}
		}

		// Cierra tanto con comilla estándar como con comilla tipográfica derecha
		if (openQuote == '"' && ch == '"') || (openQuote == '\u201c' && (ch == '\u201d' || ch == '"')) {
			l.advance()
			return token.Token{
				Type:    token.STRING,
				Literal: sb.String(),
				Line:    tokLine,
				Column:  tokCol,
			}
		}

		if ch == '\\' {
			l.advance()
			esc := l.peek()
			if esc == 0 || esc == '\n' || esc == '\r' {
				return token.Token{
					Type:    token.ILLEGAL,
					Literal: "secuencia de escape incompleta en cadena de texto",
					Line:    tokLine,
					Column:  tokCol,
				}
			}
			switch esc {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case '"':
				sb.WriteRune('"')
			case '\\':
				sb.WriteRune('\\')
			default:
				sb.WriteRune('\\')
				sb.WriteRune(esc)
			}
			l.advance()
			continue
		}

		sb.WriteRune(ch)
		l.advance()
	}
}

func (l *Lexer) readNumber(tokLine, tokCol int) token.Token {
	var sb strings.Builder
	for isDigit(l.peek()) {
		sb.WriteRune(l.advance())
	}

	// Evitar literales híbridos inválidos como 123abc
	if isIdentStart(l.peek()) {
		for isIdentPart(l.peek()) {
			sb.WriteRune(l.advance())
		}
		return token.Token{
			Type:    token.ILLEGAL,
			Literal: fmt.Sprintf("literal entero o identificador inválido %q", sb.String()),
			Line:    tokLine,
			Column:  tokCol,
		}
	}

	return token.Token{
		Type:    token.INTEGER,
		Literal: sb.String(),
		Line:    tokLine,
		Column:  tokCol,
	}
}

func (l *Lexer) readIdentifier() string {
	var sb strings.Builder
	for isIdentPart(l.peek()) {
		sb.WriteRune(l.advance())
	}
	return sb.String()
}

func isIdentStart(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isIdentPart(ch rune) bool {
	return isIdentStart(ch) || isDigit(ch)
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9' && unicode.IsDigit(ch)
}
