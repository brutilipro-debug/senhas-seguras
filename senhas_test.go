package senhas

import (
	"errors"
	"strings"
	"testing"
	"unicode"
)

func TestGerarTamanho(t *testing.T) {
	for _, tamanho := range []int{1, 4, 8, 12, 16, 32, 64} {
		for _, comSimbolos := range []bool{false, true} {
			senha, err := Gerar(tamanho, comSimbolos)
			if err != nil {
				t.Fatalf("Gerar(%d, %v): erro inesperado: %v", tamanho, comSimbolos, err)
			}
			if len([]rune(senha)) != tamanho {
				t.Errorf("Gerar(%d, %v) = %q, com %d caracteres", tamanho, comSimbolos, senha, len([]rune(senha)))
			}
		}
	}
}

func TestGerarTamanhoInvalido(t *testing.T) {
	for _, tamanho := range []int{0, -1, -16} {
		senha, err := Gerar(tamanho, true)
		if !errors.Is(err, ErrTamanhoInvalido) {
			t.Errorf("Gerar(%d, true): erro = %v, esperado ErrTamanhoInvalido", tamanho, err)
		}
		if senha != "" {
			t.Errorf("Gerar(%d, true) = %q, esperado senha vazia", tamanho, senha)
		}
	}
}

func TestGerarSemSimbolos(t *testing.T) {
	for i := 0; i < 100; i++ {
		senha, err := Gerar(20, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range senha {
			if !unicode.IsLower(c) && !unicode.IsUpper(c) && !unicode.IsDigit(c) {
				t.Fatalf("Gerar(20, false) = %q contém o símbolo %q", senha, c)
			}
		}
	}
}

func TestGerarIncluiTodasAsClasses(t *testing.T) {
	for i := 0; i < 100; i++ {
		senha, err := Gerar(12, true)
		if err != nil {
			t.Fatal(err)
		}
		var minuscula, maiuscula, numero, simbolo bool
		for _, c := range senha {
			switch {
			case unicode.IsLower(c):
				minuscula = true
			case unicode.IsUpper(c):
				maiuscula = true
			case unicode.IsDigit(c):
				numero = true
			default:
				simbolo = true
			}
		}
		if !minuscula || !maiuscula || !numero || !simbolo {
			t.Fatalf("Gerar(12, true) = %q não tem todas as classes", senha)
		}
		if !strings.ContainsAny(senha, classeSimbolos) {
			t.Fatalf("Gerar(12, true) = %q não tem nenhum símbolo da classe", senha)
		}
	}
}

func TestGerarNaoRepete(t *testing.T) {
	vistas := make(map[string]bool)
	for i := 0; i < 200; i++ {
		senha, err := Gerar(16, true)
		if err != nil {
			t.Fatal(err)
		}
		if vistas[senha] {
			t.Fatalf("senha repetida em 200 gerações: %q", senha)
		}
		vistas[senha] = true
	}
}

func TestForca(t *testing.T) {
	casos := []struct {
		senha    string
		esperado string
	}{
		{"", "fraca"},
		{"abc", "fraca"},
		{"abcdefgh", "fraca"},                  // 8 minúsculas: cerca de 38 bits
		{"aaaaaaaaaaaaaaaaaaaa", "fraca"},      // um só caractere repetido
		{"12345678", "fraca"},                  // só números
		{"Abcdef12", "media"},                  // 8 caracteres, 3 classes
		{"cavalo123", "media"},                 // 9 caracteres, 2 classes
		{"Abcdef123456", "forte"},              // 12 caracteres, 3 classes
		{"Abcdef123!@#", "forte"},              // 12 caracteres, 4 classes
		{"Xk9#mQ2$vL8!pR4&", "muito forte"},    // 16 caracteres, 4 classes
		{"Tr7!qZ2#wP9$mK4&xN8", "muito forte"}, // 20 caracteres, 4 classes
	}
	for _, caso := range casos {
		if obtido := Forca(caso.senha); obtido != caso.esperado {
			t.Errorf("Forca(%q) = %q, esperado %q", caso.senha, obtido, caso.esperado)
		}
	}
}

func TestForcaContaCaracteresNaoBytes(t *testing.T) {
	// "á" ocupa dois bytes em UTF-8, mas é um só caractere: 8 minúsculas
	// continuam sendo uma senha fraca.
	if obtido := Forca("ábcdefgh"); obtido != "fraca" {
		t.Errorf("Forca(%q) = %q, esperado %q", "ábcdefgh", obtido, "fraca")
	}
}

func TestGerarEForca(t *testing.T) {
	senha, err := Gerar(16, true)
	if err != nil {
		t.Fatal(err)
	}
	if obtido := Forca(senha); obtido != "muito forte" {
		t.Errorf("Forca(Gerar(16, true)) = %q para %q, esperado %q", obtido, senha, "muito forte")
	}
}
