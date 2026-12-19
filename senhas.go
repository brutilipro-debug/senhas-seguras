// Pacote senhas gera senhas aleatórias com crypto/rand e estima a força
// de uma senha a partir do comprimento e das classes de caracteres.
//
// A geração usa exclusivamente a fonte de aleatoriedade criptográfica do
// sistema operacional (crypto/rand) e escolhe cada índice com rand.Int, que
// rejeita valores fora do intervalo em vez de aplicar o resto de uma
// divisão. Assim, nenhum caractere fica mais provável que os outros
// (sem viés de módulo). O pacote não armazena, não registra e não envia as
// senhas geradas para lugar nenhum.
package senhas

import (
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"strings"
	"unicode"
)

// Classes de caracteres usadas na geração.
const (
	classeMinusculas = "abcdefghijklmnopqrstuvwxyz"
	classeMaiusculas = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	classeNumeros    = "0123456789"
	classeSimbolos   = "!@#$%^&*()-_=+[]{};:,.<>?"
)

// ErrTamanhoInvalido é retornado por Gerar quando o tamanho pedido não é
// positivo.
var ErrTamanhoInvalido = errors.New("senhas: o tamanho deve ser positivo")

// Gerar retorna uma senha aleatória com o tamanho indicado.
//
// A senha é formada por letras minúsculas, letras maiúsculas e números e,
// se simbolos for true, também por símbolos. Quando o tamanho é suficiente para
// todas as classes escolhidas, a senha inclui pelo menos um caractere de
// cada classe; a posição desses caracteres é embaralhada, por isso eles não
// ficam sempre no início.
//
// Toda a aleatoriedade vem de crypto/rand, com índices escolhidos por
// rand.Int (sem viés de módulo). Para uso real, prefira pelo menos 12 a 16
// caracteres. Um tamanho menor ou igual a zero retorna ErrTamanhoInvalido.
func Gerar(tamanho int, simbolos bool) (string, error) {
	if tamanho <= 0 {
		return "", ErrTamanhoInvalido
	}

	classes := []string{classeMinusculas, classeMaiusculas, classeNumeros}
	if simbolos {
		classes = append(classes, classeSimbolos)
	}
	todos := strings.Join(classes, "")

	caracteres := make([]byte, 0, tamanho)

	// Garantir uma classe de cada, quando o tamanho o permite.
	if tamanho >= len(classes) {
		for _, classe := range classes {
			c, err := escolher(classe)
			if err != nil {
				return "", err
			}
			caracteres = append(caracteres, c)
		}
	}
	for len(caracteres) < tamanho {
		c, err := escolher(todos)
		if err != nil {
			return "", err
		}
		caracteres = append(caracteres, c)
	}

	// Embaralhar (Fisher-Yates) para os caracteres garantidos não ficarem
	// em posições previsíveis.
	for i := len(caracteres) - 1; i > 0; i-- {
		j, err := indice(i + 1)
		if err != nil {
			return "", err
		}
		caracteres[i], caracteres[j] = caracteres[j], caracteres[i]
	}

	return string(caracteres), nil
}

// indice retorna um número aleatório em [0, n) sem viés de módulo:
// rand.Int rejeita e repete os valores que tornariam alguns resultados
// mais prováveis que outros.
func indice(n int) (int, error) {
	valor, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, err
	}
	return int(valor.Int64()), nil
}

// escolher retorna um caractere de s escolhido aleatoriamente. Todas as classes
// acima são ASCII, por isso um byte corresponde a um caractere.
func escolher(s string) (byte, error) {
	i, err := indice(len(s))
	if err != nil {
		return 0, err
	}
	return s[i], nil
}

// Forca estima a força de uma senha e retorna "fraca", "media", "forte" ou
// "muito forte".
//
// A estimativa combina o comprimento (em caracteres, não em bytes) com as
// classes presentes — minúsculas, maiúsculas, números e símbolos — numa
// entropia aproximada: comprimento × log2(tamanho do conjunto). Menos de
// 40 bits é "fraca", menos de 65 é "media", menos de 90 é "forte" e 90 ou
// mais é "muito forte". Uma senha vazia, ou formada por um único caractere
// repetido, é sempre "fraca".
//
// É uma estimativa simples, útil para dar uma indicação a quem escolhe uma
// senha: não detecta palavras do dicionário, datas, sequências nem senhas
// já expostas em vazamentos de dados.
func Forca(senha string) string {
	caracteres := []rune(senha)
	if len(caracteres) == 0 {
		return "fraca"
	}

	var temMinuscula, temMaiuscula, temNumero, temSimbolo bool
	repetido := true
	for _, c := range caracteres {
		if c != caracteres[0] {
			repetido = false
		}
		switch {
		case unicode.IsLower(c):
			temMinuscula = true
		case unicode.IsUpper(c):
			temMaiuscula = true
		case unicode.IsDigit(c):
			temNumero = true
		default:
			temSimbolo = true
		}
	}
	if repetido {
		return "fraca"
	}

	// Tamanho aproximado de cada classe.
	conjunto := 0
	if temMinuscula {
		conjunto += 26
	}
	if temMaiuscula {
		conjunto += 26
	}
	if temNumero {
		conjunto += 10
	}
	if temSimbolo {
		conjunto += 32
	}

	entropia := float64(len(caracteres)) * math.Log2(float64(conjunto))
	switch {
	case entropia < 40:
		return "fraca"
	case entropia < 65:
		return "media"
	case entropia < 90:
		return "forte"
	default:
		return "muito forte"
	}
}
