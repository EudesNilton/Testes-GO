package main

import (
	"fmt"
	"introducao-testes/endereco"
)

func main() {

	tipoEndereco := endereco.TipoDeEndereco("Rua Helena da Silva")
	fmt.Println(tipoEndereco)

}