package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

const (
	colorReset   = "\033[0m"
	colorBold    = "\033[1m"
	colorDim     = "\033[2m"
	colorBlue    = "\033[34m"
	colorCyan    = "\033[36m"
	colorGreen   = "\033[32m"
	colorMagenta = "\033[35m"
	colorRed     = "\033[31m"
	colorYellow  = "\033[33m"
	colorWhite   = "\033[37m"
)

var tokenMap = map[string]string{
	"lab":       "package",
	"engine":    "import",
	"mold":      "type",
	"frame":     "struct",
	"contract":  "interface",
	"hardrune":  "const",
	"sigil":     "func",
	"rune":      "var",
	"prod":      "make",
	"word":      "chan",
	"golem":     "go",
	"foil":      "defer",
	"recite":    "fmt.Println",
	"witness":   "fmt.Scanln",
	"net":       "map",
	"energy":    "for",
	"tour":      "range",
	"roll":      "continue",
	"gout":      "break",
	"rack":      "switch",
	"book":      "case",
	"oread":     "fallthrough",
	"usually":   "default",
	"opt":       "select",
	"attack":    "if",
	"defense":   "else",
	"jump":      "goto",
	"hand":      "return",
	"crash":     "panic",
	"rescue":    "recover",
	"glue":      "=",
	"spell":     ":=",
	"flux":      "==",
	"efflux":    "!",
	"lostflux":  "!=",
	"sflowflux": "<=",
	"xflowflux": ">=",
	"sflow":     "<",
	"xflow":     ">",
	"twin":      "&&",
	"gate":      "||",
}

type Token struct {
	Type   string
	Lexeme string
	Line   int
}

func paint(text, color string) string {
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return text
	}
	return color + text + colorReset
}

func printBanner() {
	fmt.Println(paint(`     .-=================================================================================-.
         .---------.  
         |_________|             *  .  *
         |  o   o  |          .    /|\   .
         |    ︹   |               / \
    -----'---------'----       *  /___\  *
   '------| GOLEM |-----'
          |_______|         
         /|  ___  |\
        /_|_/   \_|_\`, colorMagenta))
	fmt.Println(paint("  G O L E M   /   ARCANE TRANSPILER", colorBold+colorCyan))
	fmt.Println(paint("  Convierte tus runas en codigo Go", colorDim))
	fmt.Println()
}

func printSection(number, title string) {
	fmt.Printf("%s %s\n",
		paint("["+number+"]", colorBold+colorCyan),
		paint(title, colorBold+colorBlue))
}

func printError(message string) {
	fmt.Printf("%s %s\n", paint("ERROR", colorBold+colorRed), message)
}

func tokenColor(tokenType string) string {
	switch tokenType {
	case "KEYWORD":
		return colorMagenta
	case "STRING":
		return colorGreen
	case "NUMBER":
		return colorYellow
	case "SYMBOL":
		return colorCyan
	default:
		return colorWhite
	}
}

func lexerLex(input string) ([]Token, bool) {
	var tokens []Token
	line := 1
	pos := 0
	hasError := false

	for pos < len(input) {
		ch := rune(input[pos])

		if ch == '\n' {
			line++
			pos++
			continue
		}
		if unicode.IsSpace(ch) {
			pos++
			continue
		}

		if strings.HasPrefix(input[pos:], "//") {
			for pos < len(input) && input[pos] != '\n' {
				pos++
			}
			continue
		}

		if unicode.IsLetter(ch) || ch == '_' {
			start := pos
			for pos < len(input) && (unicode.IsLetter(rune(input[pos])) || unicode.IsDigit(rune(input[pos])) || input[pos] == '_') {
				pos++
			}
			word := input[start:pos]

			if _, exists := tokenMap[word]; exists {
				tokens = append(tokens, Token{"KEYWORD", word, line})
			} else {
				tokens = append(tokens, Token{"ID", word, line})
			}
			continue
		}

		if unicode.IsDigit(ch) {
			start := pos
			for pos < len(input) && (unicode.IsDigit(rune(input[pos])) || input[pos] == '.') {
				pos++
			}
			tokens = append(tokens, Token{"NUMBER", input[start:pos], line})
			continue
		}

		if ch == '"' {
			start := pos
			pos++
			for pos < len(input) && input[pos] != '"' {
				if input[pos] == '\n' {
					line++
				}
				pos++
			}
			if pos < len(input) {
				pos++
				tokens = append(tokens, Token{"STRING", input[start:pos], line})
			} else {
				printError(fmt.Sprintf("Cadena sin cerrar en la linea %d.", line))
				hasError = true
			}
			continue
		}

		if strings.ContainsRune("+-*/%{}[]():;,.&|", ch) {
			tokens = append(tokens, Token{"SYMBOL", string(ch), line})
			pos++
			continue
		}

		printError(fmt.Sprintf("Simbolo no reconocido '%c' en la linea %d.", ch, line))
		hasError = true
		pos++
	}

	return tokens, hasError
}

func transpilar(codigoFuente string) string {
	resultado := codigoFuente
	resultado = strings.ReplaceAll(resultado, "\u00A0", " ")

	keys := []string{
		"sflowflux", "xflowflux", "lostflux", "efflux",
		"engine", "hardrune", "contract", "usually", "defense", "witness", "rescue",
		"frame", "sigil", "golem", "recite", "energy", "rack", "book", "oread",
		"opt", "attack", "jump", "hand", "crash",
		"mold", "rune", "prod", "word", "foil", "net", "tour", "roll", "gout",
		"lab", "glue", "spell", "flux", "sflow", "xflow",
		"twin", "gate",
	}

	for _, k := range keys {
		v := tokenMap[k]
		pattern := `\b` + regexp.QuoteMeta(k) + `\b`
		re := regexp.MustCompile(pattern)
		resultado = re.ReplaceAllString(resultado, v)
	}

	return resultado
}

func main() {
	printBanner()

	if len(os.Args) < 2 {
		fmt.Printf("%s %s\n",
			paint("USO", colorBold+colorYellow),
			"go run ./cmd/transpilador <archivo.golem>")
		return
	}

	archivoEntrada := os.Args[1]
	contentBytes, err := os.ReadFile(archivoEntrada)
	if err != nil {
		printError(fmt.Sprintf("No se pudo leer el archivo fuente: %v", err))
		if os.IsNotExist(err) {
			fmt.Printf("%s %s\n",
				paint("SUGERENCIA", colorBold+colorYellow),
				"go run ./cmd/transpilador ./ejemplos/programa1.golem")
		}
		return
	}
	if filepath.Ext(archivoEntrada) != ".golem" {
		printError("El archivo fuente debe tener la extension .golem.")
		return
	}
	content := string(contentBytes)

	printSection("01", "ANALISIS LEXICO")
	tokens, hasLexicalError := lexerLex(content)

	for _, tok := range tokens {
		padding := 12 - len(tok.Type)
		fmt.Printf("%s %s%s %s\n",
			paint(fmt.Sprintf("[line %d]", tok.Line), colorDim),
			paint(tok.Type, tokenColor(tok.Type)),
			strings.Repeat(" ", padding),
			paint(tok.Lexeme, tokenColor(tok.Type)))
	}

	if hasLexicalError {
		fmt.Println()
		printError("Transpilacion detenida por errores lexicos.")
		return
	}

	fmt.Println()
	printSection("02", "TRANSPILACION")
	codigoGo := transpilar(content)

	if err := os.MkdirAll(filepath.Join("output", "_generated"), os.ModePerm); err != nil {
		printError(fmt.Sprintf("No se pudo crear el directorio de salida: %v", err))
		return
	}
	nombreBase := strings.TrimSuffix(filepath.Base(archivoEntrada), filepath.Ext(archivoEntrada))
	archivoSalida := filepath.Join("output", "_generated", nombreBase+".go")

	if err := os.WriteFile(archivoSalida, []byte(codigoGo), 0644); err != nil {
		printError(fmt.Sprintf("No se pudo escribir el codigo Go generado: %v", err))
		return
	}
	fmt.Printf("%s %s\n",
		paint("RUNA FORJADA", colorBold+colorGreen),
		paint(archivoSalida, colorGreen))

	nombreEjecutable := filepath.Join("output", nombreBase)
	cmd := exec.Command("go", "build", "-o", nombreEjecutable, archivoSalida)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	err = cmd.Run()
	if err != nil {
		printError(fmt.Sprintf("La compilacion de Go fallo: %v", err))
		return
	}

	fmt.Printf("%s %s\n",
		paint("GOLEM DESPERTADO", colorBold+colorGreen),
		paint(nombreEjecutable, colorGreen))
}
