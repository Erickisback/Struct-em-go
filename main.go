package main

import (
	"fmt"
)

func main() {
	type MeuprimeiroStruct struct {
		meuNome string;
		meuSobrenome string;
	}

	perfil := MeuprimeiroStruct{meuNome: "Erick", meuSobrenome: "is back"}
	fmt.Println(perfil)
}