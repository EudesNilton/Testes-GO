// Teste de unidade
package endereco

import "testing" 

type cenarioTeste struct{
	enderecoInserido string
	retornoEsperado string
}

func TestTipoDeEndereco(t *testing.T){

	cenariosTeste := []cenarioTeste{
		{"Rua ABC", "Rua"},
		{"Avenida Paulista", "Avenida"},
		{"Estrada do Sol", "Estrada"},
		{"Rodovia dos Imigrantes", "Rodovia"},
		{"Praça da Liberdade", "Tipo de endereço inválido"},
		{"RUA DOS BOBOS", "Rua"},
		{"", "Tipo de endereço inválido"},
	}

	for _, cenario := range cenariosTeste {
		tipoEnderecoRecebido := TipoDeEndereco(cenario.enderecoInserido)
		if tipoEnderecoRecebido != cenario.retornoEsperado {
			t.Errorf("Tipo de endereço esperado: %s, mas recebido: %s", 
				tipoEnderecoRecebido, 
				cenario.retornoEsperado,
			)
		}
	}


}