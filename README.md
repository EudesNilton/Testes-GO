# Testes-GO

Exemplos simples de testes unitários em Go, incluindo testes de funções e testes de interfaces.

## Estrutura do projeto

```text
.
├── main.go          # Programa principal
├── endereco/
│   ├── endereco.go        # Identificação de tipos de endereço
│   └── endereco_test.go   # Testes da função TipoDeEndereco
└── formas/
    ├── formas.go          # Interface Forma e implementações
    └── formas_test.go     # Testes de área do retângulo e do círculo
```

## Pré-requisitos

- [Go](https://go.dev/dl/) instalado
- Versão declarada no projeto: Go 1.27.3

Confira a versão instalada:

```powershell
go version
```

## Como executar

Na raiz do projeto, execute o programa principal:

```powershell
go run .
```

Saída esperada:

```text
Rua
```

## Como executar os testes

Execute todos os testes do projeto:

```powershell
go test ./...
```

Execute os testes de um pacote específico:

```powershell
go test ./endereco
go test ./formas
```

Para exibir mais detalhes durante a execução:

```powershell
go test -v ./...
```

## Exemplos praticados

### Identificação de endereço

A função `endereco.TipoDeEndereco` valida a primeira palavra do endereço. Os tipos aceitos são:

- Rua
- Avenida
- Estrada
- Rodovia

Endereços que não começam com um tipo válido retornam `Tipo de endereço inválido`.

### Cálculo de áreas

O pacote `formas` demonstra o uso de uma interface em Go:

- `Retangulo`: calcula a área multiplicando largura por altura.
- `Circulo`: calcula a área usando `π × raio²`.

`EscreverArea` recebe qualquer tipo que implemente o método `Area() float64`.

## Comandos úteis

```powershell
# Formatar os arquivos Go
go fmt ./...

# Verificar o módulo
go vet ./...

# Baixar dependências
go mod download
```