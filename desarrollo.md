# Proyecto: Procesadores de Lenguajes
## Diseño e Implementación del Lenguaje "Golem"

**Lenguaje Base:** Go (Golang)
**Temática del Nuevo Lenguaje:** Mística / Fantasía Mágica

---

## 1. Análisis del Lenguaje Base (Go)

Go es un lenguaje compilado, concurrente y de tipado estático. Para este proyecto, hemos analizado sus componentes léxicos y sintácticos fundamentales:

*   **Palabras reservadas:** `package`, `import`, `func`, `var`, `const`, `if`, `else`, `for`, `switch`, `case`, `return`, `type`, `struct`, `defer`, `panic`, `recover`, etc.
*   **Operadores:**
    *   *Aritméticos:* `+`, `-`, `*`, `/`, `%`
    *   *Relacionales:* `==`, `!=`, `<`, `>`, `<=`, `>=`
    *   *Lógicos:* `&&`, `||`, `!`
    *   *Asignación:* `=`, `:=` (declaración corta)
*   **Delimitadores:** Llaves `{}` para bloques de código, paréntesis `()` para parámetros y agrupaciones, corchetes `[]` para arreglos/slices. Las declaraciones no requieren punto y coma `;` al final de la línea.
*   **Tipos de datos básicos:** `int`, `float64`, `string`, `bool`.
*   **Estructuras de control:** Condicionales (`if`, `else if`, `else`), ciclos (`for` actúa como while y for tradicional), manejo de errores clásico (múltiples retornos) y control de pánico (`panic`, `recover`, `defer`).
*   **Orientación a Objetos:** Go no usa clases; utiliza `struct` (estructuras) y asocia funciones a ellas (métodos) mediante "receivers".

---

## 2. Diseño del Nuevo Lenguaje: Golem

Hemos reemplazado la sintaxis tradicional de Go por un vocabulario basado en hechicería, runas y magia.

### Tabla de Equivalencias (Golem vs Go)

| Lenguaje Golem (Nuevo) | Lenguaje Base (Go) | Descripción / Función |
| :--- | :--- | :--- |
| `lab` | `package` | Declaración del paquete/módulo |
| `engine` | `import` | Importación de librerías |
| `sigil` | `func` | Declaración de función |
| `rune` | `var` | Declaración de variable estándar |
| `hardrune` | `const` | Declaración de constante |
| `glue` | `=` | Operador de asignación |
| `spell` | `:=` | Declaración y asignación corta |
| `attack` | `if` | Condicional principal (Si) |
| `defense` | `else` | Condicional alternativo (Sino) |
| `energy` | `for` | Ciclo (repetir/mientras) |
| `gout` | `break` | Romper ciclo |
| `roll` | `continue` | Continuar a la siguiente iteración |
| `hand` | `return` | Retornar valor |
| `recite` | `fmt.Println` | Imprimir en pantalla |
| `witness` | `fmt.Scanln` | Leer entrada del teclado |
| `mold` | `type` | Definición de un tipo |
| `frame` | `struct` | Estructura (Equivalente a Clase) |
| `crash` | `panic` | Lanzar excepción (Lanzar) |
| `rescue` | `recover` | Capturar excepción (Capturar) |
| `foil` | `defer` | Ejecutar al final (Finalmente) |
| `twin` | `&&` | Operador lógico AND |
| `gate` | `\|\|` | Operador lógico OR |
| `efflux` | `!` | Operador lógico NOT |
| `flux` | `==` | Igualdad |
| `lostflux` | `!=` | Diferencia |
| `sflow` | `<` | Menor que |
| `xflow` | `>` | Mayor que |
| `sflowflux` | `<=` | Menor o igual que |
| `xflowflux` | `>=` | Mayor o igual que |

---

## 3. Tabla Léxica

| Token | Patrón (Regex) | Ejemplo en Golem |
| :--- | :--- | :--- |
| **ID** | `[a-zA-Z_][a-zA-Z0-9_]*` | `poder_magico`, `contador1` |
| **INT_NUMBER** | `[0-9]+` | `42`, `100` |
| **REAL_NUMBER**| `[0-9]+\.[0-9]+` | `3.1415` |
| **STRING** | `"[^"]*"` | `"Hola Mundo"` |
| **KEYWORD** | (Coincidencia exacta del mapa) | `sigil`, `attack`, `spell` |
| **SYMBOL** | `[\+\-\*/%\{\}\[\]\(\):;,\.&\|]` | `{`, `+`, `(` |

---

## 4. Gramática (EBNF)

A continuación, la gramática simplificada en EBNF para las estructuras de Golem:

```ebnf
<Programa>       ::= "lab" <ID> <Importaciones> <Declaraciones>
<Importaciones>  ::= "engine" <STRING> | "engine" "(" <STRING>* ")"
<Declaraciones>  ::= (<VariableGlobal> | <Funcion> | <Estructura>)*

<Estructura>     ::= "mold" <ID> "frame" "{" <DefinicionAtributos> "}"
<DefinicionAtributos> ::= (<ID> <Tipo>)*

<VariableGlobal> ::= "rune" <ID> <Tipo> [ "glue" <Expresion> ]
<Tipo>           ::= "int" | "float64" | "string" | "bool" | <ID>

<Funcion>        ::= "sigil" <ID> "(" <Parametros> ")" <TipoRetorno> "{" <Cuerpo> "}"
<Parametros>     ::= [ <ID> <Tipo> ("," <ID> <Tipo>)* ]
<TipoRetorno>    ::= [ <Tipo> ]
<Cuerpo>         ::= <Instruccion>*

<Instruccion>    ::= <Asignacion> 
                   | <Condicional> 
                   | <Ciclo> 
                   | <Retorno> 
                   | <LlamadaFuncion> 
                   | <ManejoErrores>

<Asignacion>     ::= <ID> "glue" <Expresion> 
                   | <ID> "spell" <Expresion>
<Condicional>    ::= "attack" <Expresion> "{" <Cuerpo> "}" [ "defense" "{" <Cuerpo> "}" ]
<Ciclo>          ::= "energy" [ <Asignacion> ";" <Expresion> ";" <Asignacion> ] "{" <Cuerpo> "}"
<LlamadaFuncion> ::= <ID> "(" [ <Expresion> ("," <Expresion>)* ] ")"
<Retorno>        ::= "hand" <Expresion>
<ManejoErrores>  ::= "foil" <LlamadaFuncion> | "crash" "(" <Expresion> ")"
```

---

## 5. Ejemplos de Programas en Golem (Archivos de Prueba)

### Archivo 1: `ejemplos/programa1.golem` (Variables, Tipos, E/S y Condicionales)
Demuestra la declaración de variables, lectura/escritura y estructuras condicionales (if/else).

```go
lab main
engine "fmt"

sigil main() {
    rune x int glue 20
    recite("El valor de x es:", x)
    
    attack x xflow 5 {
        recite("Mayor que 5")
    } defense {
        recite("Menor o igual a 5")
    }
}
```

### Archivo 2: `ejemplos/programa2.golem` (Ciclos, Arreglos/Listas y Funciones)
Demuestra un ciclo `for` (energy), uso de "slices" (listas en Go) y funciones con parámetros y retorno.

```go
lab main
engine "fmt"

// Función para sumar elementos
sigil sumar(lista []int, n int) int {
    total spell 0
    energy i spell 0; i sflow n; i++ {
        total glue total + lista[i]
    }
    hand total
}

sigil main() {
    numeros spell []int{4, 8, 15, 16}
    resultado spell sumar(numeros, 4)
    
    attack resultado xflow 40 twin resultado sflow 50 {
        recite("La suma es", resultado)
    } defense {
        recite("Fuera de rango")
    }
}
```

### Archivo 3: `ejemplos/programa3.golem` (Objetos/Estructuras y Excepciones)
Demuestra cómo Golem maneja la POO mediante estructuras y métodos (receivers), así como el manejo de excepciones usando defer/panic/recover.

```go
lab main
engine "fmt"

// Definición de clase (estructura en Go)
mold Cuenta frame {
    titular string
    saldo   int
}

// Método de la clase (receiver)
sigil (c *Cuenta) retirar(valor int) int {
    attack valor xflow c.saldo {
        crash("Saldo insuficiente") // Lanzar excepción
    }
    c.saldo glue c.saldo - valor
    hand c.saldo
}

sigil main() {
    // Función anónima para capturar excepciones (try/catch)
    foil sigil() {
        attack err spell rescue(); err lostflux nil {
            recite("Error capturado:", err)
        }
        recite("Operación finalizada")
    }()

    // Creación de objeto
    c spell Cuenta{titular: "Ana", saldo: 100}
    
    recite("Nuevo saldo:", c.retirar(30))
    recite("Intentando retirar 200...")
    c.retirar(200) // Esto disparará el "crash"
}
```

### Archivo 4: `ejemplos/programa_error.golem` (Errores Léxicos y Sintácticos)
Este archivo se utiliza para probar la tolerancia a fallos del escáner léxico.

```go
lab main
engine "fmt"

sigil main() {
    numero spell 10
    ? // Error lexico: simbolo no reconocido
    
    attack numero flux 10 {
        recite("Faltan llaves"
    // Error sintactico: falta cerrar paréntesis y llaves
}
```