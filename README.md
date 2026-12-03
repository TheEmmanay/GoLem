# Transpilador Golem

Transpilador educativo escrito en Go que convierte palabras reservadas del
lenguaje Golem a su equivalente en Go y compila el resultado.

## Requisitos

- Go 1.20 o posterior instalado y disponible en `PATH`.

## Inicio rapido

Desde la raiz del proyecto, transpila y compila uno de los ejemplos:

```powershell
go run ./cmd/transpilador ./ejemplos/programa1.golem
```

El programa muestra los tokens reconocidos, guarda el codigo Go en
`output/_generated/` y el ejecutable en `output/`. Consulta [MANUAL.md](MANUAL.md)
para mas detalles sobre el uso y la extension de archivo `.golem`.

## Estructura

```text
cmd/transpilador/   Codigo fuente del transpilador
ejemplos/           Programas de prueba en Golem (.golem)
output/             Ejecutables generados (ignorado por Git)
output/_generated/  Codigo Go generado
desarrollo.md       Diseno, vocabulario y gramatica del lenguaje
MANUAL.md           Manual de uso
```
