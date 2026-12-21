// Teste de unidade
package endereco

import "testing"

func TestTipoDeEndereco(t *testing.T){
	enderecoTeste := "Avenida Paulista"

	tipoEsperado := "Avenida"

	tipoEnderecoRecebido := TipoDeEndereco(enderecoTeste)

	if tipoEnderecoRecebido != tipoEsperado {
		t.Errorf("Tipo de endereço esperado: %s, mas recebido: %s", 
			tipoEsperado, 
			tipoEnderecoRecebido,
		)
	}
}

