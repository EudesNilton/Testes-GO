package formas

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	t.Run("Retângulo", func(t *testing.T) {
		ret := Retangulo{Largura: 12, Altura: 6}
		areaEsperada := float64(72)
		areaRecebida := ret.Area()

		if areaRecebida != areaEsperada {
			t.Errorf("Área esperada: %.2f, mas recebida: %.2f", areaEsperada, areaRecebida)
		}

	})

	t.Run("Círculo", func(t *testing.T) {
		circ := Circulo{Raio: 10}
		areaEsperada := float64(math.Pi * 100) // π * r², onde r = 10
		areaRecebida := circ.Area()

		if areaRecebida != areaEsperada {
			t.Errorf("Área esperada: %.2f, mas recebida: %.2f", areaEsperada, areaRecebida)
		}

	})


}