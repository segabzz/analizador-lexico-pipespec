package token

// TokenType representa el tipo léxico de un token en PipeSpec.
type TokenType string

// Category representa la categoría léxica definida en la tabla de símbolos.
type Category string

const (
	CategoryKeyword   Category = "Palabras Reservadas"
	CategoryLiteral   Category = "Literales"
	CategoryIdent     Category = "Identificadores"
	CategoryOperator  Category = "Operadores"
	CategoryDelimiter Category = "Delimitadores"
	CategoryVirtual   Category = "Control Virtual"
	CategorySpecial   Category = "Especiales"
)

const (
	// Especiales
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	// Palabras Reservadas
	PIPELINE   TokenType = "PIPELINE"
	STAGE      TokenType = "STAGE"
	DEPENDS_ON TokenType = "DEPENDS_ON"
	IMAGE      TokenType = "IMAGE"
	TIMEOUT    TokenType = "TIMEOUT"
	WHEN       TokenType = "WHEN"
	EXEC       TokenType = "EXEC"

	// Literales
	STRING  TokenType = "STRING"
	INTEGER TokenType = "INTEGER"
	BOOLEAN TokenType = "BOOLEAN"

	// Identificadores
	IDENT TokenType = "IDENT"

	// Operadores
	ASSIGN TokenType = "ASSIGN"
	EQ     TokenType = "EQ"
	NEQ    TokenType = "NEQ"
	AND    TokenType = "AND"
	OR     TokenType = "OR"

	// Delimitadores
	COLON           TokenType = "COLON"
	LBRACKET        TokenType = "LBRACKET"
	RBRACKET        TokenType = "RBRACKET"
	DOUBLE_LBRACKET TokenType = "DOUBLE_LBRACKET"
	DOUBLE_RBRACKET TokenType = "DOUBLE_RBRACKET"
	COMMA           TokenType = "COMMA"
	LPAREN          TokenType = "LPAREN"
	RPAREN          TokenType = "RPAREN"

	// Control Virtual
	NEWLINE TokenType = "NEWLINE"
	INDENT  TokenType = "INDENT"
	DEDENT  TokenType = "DEDENT"
)

// Token almacena la unidad léxica reconocida y su posición en el código fuente.
type Token struct {
	Type    TokenType `json:"type"`
	Literal string    `json:"literal"`
	Line    int       `json:"line"`
	Column  int       `json:"column"`
}

var keywords = map[string]TokenType{
	"pipeline":   PIPELINE,
	"stage":      STAGE,
	"depends_on": DEPENDS_ON,
	"image":      IMAGE,
	"timeout":    TIMEOUT,
	"Timeout":    TIMEOUT, // Compatibilidad con tabla de propuesta
	"when":       WHEN,
	"exec":       EXEC,
	"true":       BOOLEAN,
	"false":      BOOLEAN,
}

// LookupIdent determina si un identificador corresponde a una palabra reservada o booleano.
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

type tokenMeta struct {
	category    Category
	description string
}

var metadata = map[TokenType]tokenMeta{
	PIPELINE:        {CategoryKeyword, "Inicia la declaración global del flujo de CI/CD."},
	STAGE:           {CategoryKeyword, "Define una unidad de trabajo o etapa dentro del pipeline."},
	DEPENDS_ON:      {CategoryKeyword, "Cláusula opcional que establece el grafo de dependencias de una etapa."},
	IMAGE:           {CategoryKeyword, "Especifica el contenedor o imagen de ejecución."},
	TIMEOUT:         {CategoryKeyword, "Tiempo límite de ejecución en segundos."},
	WHEN:            {CategoryKeyword, "Guarda lógica condicional para ejecutar la etapa."},
	EXEC:            {CategoryKeyword, "Encabezado del bloque de comandos a ejecutar."},
	STRING:          {CategoryLiteral, "Cadena de texto entrecomillada (nombres, rutas, imágenes)."},
	INTEGER:         {CategoryLiteral, "Valor numérico entero positivo (duraciones)."},
	BOOLEAN:         {CategoryLiteral, "Literal lógico de estado para guardas."},
	IDENT:           {CategoryIdent, "Variable de entorno o contexto evaluada."},
	ASSIGN:          {CategoryOperator, "Operador de asignación clave-valor en propiedades."},
	EQ:              {CategoryOperator, "Comparación relacional de igualdad en guardas."},
	NEQ:             {CategoryOperator, "Comparación relacional de desigualdad en guardas."},
	AND:             {CategoryOperator, "Conjunción lógica en expresiones condicionales."},
	OR:              {CategoryOperator, "Disyunción lógica en expresiones condicionales."},
	COLON:           {CategoryDelimiter, "Delimitador de apertura de bloque tras directivas."},
	LBRACKET:        {CategoryDelimiter, "Apertura de lista de dependencias."},
	RBRACKET:        {CategoryDelimiter, "Cierre de lista de dependencias."},
	DOUBLE_LBRACKET: {CategoryDelimiter, "Apertura estricta de guarda de control."},
	DOUBLE_RBRACKET: {CategoryDelimiter, "Cierre estricto de guarda de control."},
	COMMA:           {CategoryDelimiter, "Separador de elementos en listas de dependencias."},
	LPAREN:          {CategoryDelimiter, "Apertura de agrupación en expresiones lógicas."},
	RPAREN:          {CategoryDelimiter, "Cierre de agrupación en expresiones lógicas."},
	NEWLINE:         {CategoryVirtual, "Final formal de sentencia lógica."},
	INDENT:          {CategoryVirtual, "Incremento en la pila de indentación de bloque."},
	DEDENT:          {CategoryVirtual, "Decremento en la pila de indentación de bloque."},
	EOF:             {CategorySpecial, "Fin del archivo fuente."},
	ILLEGAL:         {CategorySpecial, "Carácter o secuencia léxica no válida."},
}

// Category devuelve la categoría léxica del token.
func (t Token) Category() Category {
	if m, ok := metadata[t.Type]; ok {
		return m.category
	}
	return CategorySpecial
}

// Description devuelve la descripción sintáctica del token.
func (t Token) Description() string {
	if m, ok := metadata[t.Type]; ok {
		return m.description
	}
	return "Token desconocido."
}
