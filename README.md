# PipeSpec — Analizador Léxico

**PipeSpec** es un Lenguaje Específico de Dominio (DSL) para describir pipelines de CI/CD (etapas, imágenes, dependencias y condiciones de ejecución). Este repositorio contiene su analizador léxico —con control de indentación estilo Python y reporte de errores con línea y columna— junto con el parser, el AST y el validador que lo consumen, implementados en **Go**.

---

## Información del Curso

- **Materia:** Programación de Sistemas Base I
- **Institución:** Universidad Autónoma de Tamaulipas
- **Semestre:** 8° Semestre
- **Profesor:** Dr. Dante Muñoz Quintero

## Integrantes del Equipo

| Nombre | Matrícula |
| :--- | :--- |
| Taesoo Kim Martínez | 2221335007 |
| Pablo Daniel Mendez Guerrero | 2223330178 |
| Sergio Gabriel Zertuche Zamora | 2171390053 |
| Lesly Dariana Aguilar Gomez | 2221330001 |

---

## Descripción del Lenguaje

Un programa PipeSpec declara un `pipeline` con nombre; dentro de él se definen variables y una o más etapas (`stage`). Cada etapa puede depender de otras (`depends_on`), usar una imagen de contenedor (`image`), limitar su duración (`timeout`), condicionar su ejecución (`when`) y listar los comandos a correr (`exec`). Los bloques se delimitan por **indentación** (como en Python) y los comentarios inician con `#`.

```text
pipeline "deploy-service":
    branch = "main"
    dry_run = false

    stage "test" depends_on ["lint"]:
        image = "golang:1.24"
        timeout = 300
        when = [[ branch == "main" && dry_run == false ]]
        exec:
            "go test -v ./..."
```

### Gramática (EBNF)

```ebnf
Program        = { PipelineDecl } EOF ;
PipelineDecl   = "pipeline" STRING ":" NEWLINE INDENT { VarAssignStmt } { StageDecl } DEDENT ;
VarAssignStmt  = IDENT "=" ( STRING | INTEGER | BOOLEAN | Expression ) NEWLINE ;
StageDecl      = "stage" STRING [ "depends_on" "[" [ STRING { "," STRING } ] "]" ] ":" NEWLINE INDENT { StageProperty } DEDENT ;
StageProperty  = ImageStmt | TimeoutStmt | WhenStmt | ExecBlock ;
ImageStmt      = "image" "=" STRING NEWLINE ;
TimeoutStmt    = "timeout" "=" INTEGER NEWLINE ;
WhenStmt       = "when" "=" "[[" Expression "]]" NEWLINE ;
ExecBlock      = "exec" ":" NEWLINE INDENT STRING NEWLINE { STRING NEWLINE } DEDENT ;

Expression     = LogicalOrExpr ;
LogicalOrExpr  = LogicalAndExpr { "||" LogicalAndExpr } ;
LogicalAndExpr = EqualityExpr { "&&" EqualityExpr } ;
EqualityExpr   = PrimaryExpr [ ( "==" | "!=" ) PrimaryExpr ] ;
PrimaryExpr    = IDENT | STRING | INTEGER | BOOLEAN | "(" Expression ")" ;
```

---

## Tokens Reconocidos

| Categoría Léxica | Tokens | Patrón / Lexema |
| :--- | :--- | :--- |
| **Palabras Reservadas** | `PIPELINE`, `STAGE`, `DEPENDS_ON`, `IMAGE`, `TIMEOUT`, `WHEN`, `EXEC` | `pipeline`, `stage`, `depends_on`, `image`, `timeout`, `when`, `exec` |
| **Literales** | `STRING`, `INTEGER`, `BOOLEAN` | `"[^"\n]*"`, `[0-9]+`, `true \| false` |
| **Identificadores** | `IDENT` | `[a-zA-Z_][a-zA-Z0-9_]*` |
| **Operadores** | `ASSIGN`, `EQ`, `NEQ`, `AND`, `OR` | `=`, `==`, `!=`, `&&`, `\|\|` |
| **Delimitadores** | `COLON`, `LBRACKET`, `RBRACKET`, `DOUBLE_LBRACKET`, `DOUBLE_RBRACKET`, `COMMA`, `LPAREN`, `RPAREN` | `:`, `[`, `]`, `[[`, `]]`, `,`, `(`, `)` |
| **Control Virtual** | `NEWLINE`, `INDENT`, `DEDENT` | fin de línea lógica; aumento/disminución de indentación |
| **Especiales** | `EOF`, `ILLEGAL` | fin de archivo; símbolo o secuencia no válida |

### Errores léxicos detectados

| Caso | Ejemplo | Mensaje |
| :--- | :--- | :--- |
| Símbolo desconocido | `$`, `@` | `carácter no reconocido '$'` |
| Identificador / literal inválido | `123abc` | `literal entero o identificador inválido "123abc"` |
| Operador incompleto | `&`, `\|`, `!` | `operador incompleto '&' (se esperaba '&&')` |
| Cadena sin cerrar | `"texto` | `cadena de texto sin cerrar antes del fin de línea` |
| Indentación inconsistente | nivel que no coincide con un bloque previo | `indentación inconsistente: nivel 2 no coincide...` |

Cada error incluye **línea y columna**, y el lexer continúa para reportar todos los errores de una sola pasada.

---

## Estructura del Repositorio

```text
analizador-lexico-pipespec/
├── README.md
├── LICENSE
├── .gitignore
├── go.mod
├── cmd/pipespec/main.go          # Punto de entrada / CLI del analizador
├── internal/
│   ├── token/token.go            # Definición de tokens y palabras reservadas
│   ├── lexer/lexer.go            # Lógica central del analizador léxico y manejo de errores
│   ├── lexer/lexer_test.go       # Pruebas unitarias del lexer
│   ├── lexer/files_test.go       # Pruebas automáticas sobre tests/valid y tests/invalid
│   ├── ast/                      # Nodos del AST y visualizadores (árbol, JSON, DOT)
│   ├── parser/                   # Parser recursivo descendente + Pratt
│   └── validator/                # Validación semántica, ciclos y orden topológico
├── grammar/
│   └── pipespec.ebnf             # Reglas léxicas y gramática formal (EBNF)
├── examples/                     # Ejemplos .pspec y exportaciones del AST
├── tests/
│   ├── valid/                    # programa1.pspec, programa2.pspec
│   ├── invalid/                  # errores1.pspec, errores2.pspec
│   └── io_txt/                   # Archivos (.txt) de entrada y salida generados por el lexer
├── docs/
│   ├── entregable_final.pdf      # Reporte PDF de demostración funcional (entregable final)
│   ├── Especificacion_del_proyecto_lexer.pdf
│   └── diagrama_automata.png     # Diagrama del autómata finito determinista del lexer
└── capturas/                     # Capturas reales de ejecución (captura01.png - captura05.png)
```

---

## Cómo Ejecutar

**Requisitos:** [Go](https://go.dev/dl/) 1.24 o superior.

```bash
# 1. Clonar el repositorio y entrar a la carpeta
git clone https://github.com/segabzz/analizador-lexico-pipespec.git
cd analizador-lexico-pipespec

# 2. Compilar el binario
go build -o pipespec ./cmd/pipespec          # en Windows: go build -o pipespec.exe ./cmd/pipespec

# 3. Ejecutar el análisis completo (tokens + AST + validación)
./pipespec tests/valid/programa1.pspec

# 4. Solo la tabla de tokens (modo lexer)
./pipespec -tokens tests/valid/programa1.pspec

# 5. Probar archivos con errores léxicos
./pipespec -tokens tests/invalid/errores1.pspec
./pipespec -tokens tests/invalid/errores2.pspec

# 6. Ejecutar todas las pruebas automáticas
go test -v ./...
```

Opciones de la CLI: `-tokens` (solo lexer), `-ast` (AST y validación), `-json <ruta>` (exporta el AST a JSON) y `-dot <ruta>` (exporta a Graphviz DOT).

---

## Ejemplos de Uso

### Entrada válida

```text
pipeline "p":
    branch = "main"
    stage "a":
        image = "x"
        exec:
            "ls"
```

### Salida esperada (`./pipespec -tokens programa.pspec`)

```text
=== CATÁLOGO DE TOKENS RECONOCIDOS ===
#    CATEGORÍA LÉXICA     TOKEN        LEXEMA     POS (L:C)
1    Palabras Reservadas  PIPELINE     pipeline   1:1
2    Literales            STRING       "p"        1:10
3    Delimitadores        COLON        :          1:13
4    Control Virtual      NEWLINE      \n         1:14
5    Control Virtual      INDENT       Virtual    2:1
6    Identificadores      IDENT        branch     2:5
7    Operadores           ASSIGN       =          2:12
8    Literales            STRING       "main"     2:14
...
```

### Entrada con errores (`tests/invalid/errores1.pspec`)

```text
pipeline "errores-simbolos":
    stage "a":
        image = "golang:1.24"
        costo = $
        mail = @var
        build = 123abc
        timeout = 60
```

### Salida esperada

```text
=== ERRORES LÉXICOS ===
[Error Léxico] Línea 5, Col 17: carácter no reconocido '$'
[Error Léxico] Línea 6, Col 16: carácter no reconocido '@'
[Error Léxico] Línea 7, Col 17: literal entero o identificador inválido "123abc"
```

---

## Pruebas

| Archivo | Tipo | Qué verifica |
| :--- | :--- | :--- |
| `tests/valid/programa1.pspec` | Válido | Variables, `depends_on`, `timeout`, guarda con `&&` |
| `tests/valid/programa2.pspec` | Válido | Múltiples dependencias, paréntesis, `\|\|`, `!=`, varios comandos |
| `tests/invalid/errores1.pspec` | Inválido | `$`, `@var`, `123abc` |
| `tests/invalid/errores2.pspec` | Inválido | Flotante, `&`, `\|`, `!`, cadena sin cerrar, indentación inconsistente |

Además, en `tests/io_txt/` se encuentran los archivos planos `.txt` de entrada y salida generados directamente por el analizador léxico para cada caso de prueba.

`go test ./...` recorre automáticamente ambas carpetas: los archivos válidos no deben producir errores léxicos y los inválidos deben producir errores con línea y columna.
