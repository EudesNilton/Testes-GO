package endereco

import "strings"

// TipoDeEndereco verifica se o endereço fornecido contém um tipo válido (rua, avenida, estrada ou rodovia).
func TipoDeEndereco(endereco string) string {

	tiposValidos := []string{"rua", "avenida", "estrada", "rodovia"}

	enderecoMinusculo := strings.ToLower(endereco)

	primeiraPalavra := strings.Split(enderecoMinusculo, " ")[0]

	enderecoTemUmTipoValido := false

	for _, tipo := range tiposValidos {
		if primeiraPalavra == tipo {
			enderecoTemUmTipoValido = true
			break
		}
	}

	if enderecoTemUmTipoValido {
		return strings.Title(primeiraPalavra)
	}

	return "Tipo de endereço inválido"
}