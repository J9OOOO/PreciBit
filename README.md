# PreciBit
É apenas um hobby essa biblioteca, não será grande ou profissional...

Dependências externas totais: 0

A proposta da biblioteca é ser bem fácil de usar, sem forçar o usuário a usar obrigatoriamente os métodos internos
Sem precisar definir explicitamente a precisão dos números sempre, praticamente uma interface mais amigável

O PreciBit foi implementado em BigFloat e também tem sua própria forma de calcular algumas operações, como o seno ou o cosseno, já que eles não foram implementados no BigFloat

Não garanto que ele vai ser o mais rápido ou mais preciso universalmente, usei o princípio da simplicidade para fazer as operações

Sobre benchmarks:
Não é o foco, como dito, e não me surpreenderia se fosse mais lento que outras bibliotecas

Eu apenas vou listar o que foi implementado:

add sub mul div
sin cos tan
asin acos atan
sinh cosh
asinh acosh atanh
atan2
pow nrt nrt2
exp ln

Exemplo de uso:

package main

import (
	"fmt"
	"precibit/PreciBit"
)

func main() {
	fmt.Println(PreciBit.NewDecimal(1).Sin())
}

Obs:
O NewDecimal pode usar a precisão que foi escolhida como escolhida via SetPrecision ou escolher por si mesmo, exemplo:
NewDecimal(2)
NewDecimal(2, 256)

Para a conversão de BigFloat, usa sua precisão caso for omitida

O padrão da biblioteca é 128 bits

nrt2 = a ** (b/c)
nrt = a ** (1/c)

O pow para a < 0 e b fracionário dá erro, use o nrt2 caso precisar
0 ** 0 gera erro
