# senhas-seguras

Biblioteca em Go, sem dependências, para gerar senhas aleatórias com
`crypto/rand` e estimar a força de uma senha a partir do comprimento e das
classes de caracteres.

## Instalação

```bash
go get github.com/brutilipro-debug/senhas-seguras
```

Requer Go 1.21 ou mais recente.

## Uso

```go
package main

import (
	"fmt"
	"log"

	"github.com/brutilipro-debug/senhas-seguras"
)

func main() {
	senha, err := senhas.Gerar(16, true)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(senha)              // 16 caracteres, com símbolos
	fmt.Println(senhas.Forca(senha)) // muito forte

	semSimbolos, err := senhas.Gerar(20, false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(semSimbolos) // só letras e números

	fmt.Println(senhas.Forca("abc123"))       // fraca
	fmt.Println(senhas.Forca("Abcdef123456")) // forte
}
```

## Como funciona

`Gerar(tamanho, simbolos)` monta a senha com letras minúsculas, letras
maiúsculas e números e, se `simbolos` for `true`, também com símbolos.
Quando o tamanho é suficiente para todas as classes escolhidas, a senha
inclui pelo menos um caractere de cada classe, em posições embaralhadas.
Um tamanho menor ou igual a zero retorna `ErrTamanhoInvalido`.

Toda a aleatoriedade vem de `crypto/rand`, a fonte criptográfica do sistema
operacional, e cada índice é escolhido com `rand.Int`. Isso importa: pegar
um byte aleatório e aplicar o resto da divisão pelo tamanho do conjunto
(`% len(conjunto)`) deixa os primeiros caracteres mais prováveis que os
últimos, porque 256 quase nunca é múltiplo desse tamanho. O `rand.Int`
descarta e sorteia de novo os valores que causariam esse viés, então todos
os caracteres têm exatamente a mesma chance. Nada de `math/rand`, cuja
sequência pode ser prevista a partir da semente.

`Forca(senha)` retorna `"fraca"`, `"media"`, `"forte"` ou `"muito forte"`.
A estimativa combina o comprimento, contado em caracteres e não em bytes,
com as classes presentes, numa entropia aproximada de
`comprimento × log2(tamanho do conjunto)`: menos de 40 bits é fraca, menos
de 65 é média, menos de 90 é forte e 90 ou mais é muito forte. Senha vazia,
ou feita de um único caractere repetido, é sempre fraca.

É uma indicação simples, não uma auditoria: ela não detecta palavras do
dicionário, datas, sequências de teclado nem senhas já expostas em
vazamentos de dados. O comprimento continua sendo o fator que mais pesa —
uma senha longa e aleatória ganha de uma curta cheia de símbolos. Para uso
real, prefira de 12 a 16 caracteres ou mais, uma senha diferente para cada
serviço e um gerenciador de senhas para guardá-las.

A biblioteca não armazena, não registra e não envia as senhas geradas para
lugar nenhum: tudo acontece na memória do seu programa.

Quem não programa em Go pode [criar senha forte online grátis](https://utiliprobr.com/gerador-de-senhas), escolhendo o comprimento e as classes de caracteres direto no navegador, sem cadastro.

## Testes

```bash
go test ./...
```

## Licença

MIT.
