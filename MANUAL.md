# Manual de uso de Golem

## 1. Requisitos

Instala Go 1.20 o posterior y comprueba que el comando `go` este disponible:

```powershell
go version
```

Ejecuta los comandos desde la carpeta raiz del proyecto.

## 2. Probar un ejemplo o crear un programa

Los archivos fuente de Golem usan la extension `.golem`. Para probar el
transpilador sin crear archivos, usa uno de los ejemplos incluidos, por
ejemplo `ejemplos/programa1.golem`.

Tambien puedes crear `ejemplos/mi_programa.golem` con este contenido:

```go
lab main
engine "fmt"

sigil main() {
    recite("Hola desde Golem")
}
```

Las palabras propias de Golem se traducen a Go; por ejemplo, `lab` se
convierte en `package`, `sigil` en `func` y `recite` en `fmt.Println`.
Consulta [desarrollo.md](desarrollo.md) para ver el vocabulario y el diseno
del lenguaje.

## 3. Transpilar y compilar

Pasa la ruta de un archivo `.golem` existente como argumento. Para el ejemplo
incluido:

```powershell
go run ./cmd/transpilador ./ejemplos/programa1.golem
```

Si creaste el archivo del paso anterior, ejecuta:

```powershell
go run ./cmd/transpilador ./ejemplos/mi_programa.golem
```

El transpilador primero muestra el analisis lexico. Si no encuentra errores
lexicos, escribe el codigo Go en `output/_generated/mi_programa.go` y trata de
compilarlo a un ejecutable en `output/mi_programa`.

Si el nombre del archivo fuente ya existe en `output/`, el resultado anterior
con ese nombre se reemplaza.

La consola muestra el analisis con colores y arte ASCII. Para desactivar los
colores (por ejemplo, al guardar la salida en un archivo), define la variable
de entorno `NO_COLOR`.

## 4. Ejemplos incluidos

| Archivo | Contenido |
| --- | --- |
| `ejemplos/programa1.golem` | Variables, salida y condicionales |
| `ejemplos/programa2.golem` | Ciclos, slices y funciones |
| `ejemplos/programa3.golem` | Estructuras, metodos y manejo de errores |
| `ejemplos/programa_error.golem` | Entrada con error lexico para probar el analizador |

El ejemplo con errores se detiene durante el analisis lexico y no genera una
salida compilada; esto es lo esperado.

## 5. Directorio de salida

Los ejecutables producidos se guardan en `output/` y el codigo Go intermedio
en `output/_generated/`. El directorio esta excluido de Git mediante
`.gitignore`, por lo que no es necesario versionar los archivos generados.

## 6. Errores comunes

- **Extension incorrecta:** usa `.golem` para los archivos fuente.
- **No se puede leer el archivo:** verifica la ruta y que el archivo exista.
- **Error lexico:** revisa los simbolos no reconocidos o las cadenas sin cerrar.
- **Error de compilacion:** inspecciona el Go generado en `output/_generated/` y corrige
  la sintaxis o el uso del lenguaje en el archivo fuente.
