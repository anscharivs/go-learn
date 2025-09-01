package basics

import (
	"fmt"
)

func PrintBasics() {
	fmt.Println("Hola mundo")
	fmt.Println("En Go si una función empieza con MAYÚSCULA es importada, es decir pública")
	fmt.Println("En Go no se usa ; pero el compilador sí lo pone")
	fmt.Println("Se pueden omitir tipos si son iguales al declarar función add(x, y int)")
	fmt.Println("Un array es de longitud fija y se declara array [5]int")
	fmt.Println("Un slice es de longitud variable y se declara array []int")
	fmt.Println("La firma de una función debe terminar con el { en la misma línea")
	fmt.Println("Declaración corta de variables variableName := initialValue")
	fmt.Println("No hay () en ifs o fors")
	fmt.Println("Comentarios con //")
}
