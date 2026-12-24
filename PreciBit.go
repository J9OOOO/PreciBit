package PreciBit

import (
	"fmt"
	"math"
	"math/big"
)

var precBits uint = 128

//Não garanto que irá gostar das implementações...

/*

func main() {
	SetPrecision(256)
	a := NewDecimal("0.5")
	SetPrecision(256)
	b := NewDecimal("1.1341834890143")

	fmt.Println(a.pow(b))
}

*/

type Decimal struct {
	valor    big.Float
	precBits uint
}

func SetPrecision(p uint) {
	precBits = p
}

func (a Decimal) add(b Decimal) Decimal {
	f := new(big.Float).SetPrec(a.precBits)
	f.Add(&a.valor, &b.valor)

	return Decimal{
		*f,
		a.precBits,
	}
}

func (a Decimal) sub(b Decimal) Decimal {
	f := new(big.Float).SetPrec(a.precBits)
	f.Sub(&a.valor, &b.valor)

	return Decimal{
		*f,
		a.precBits,
	}
}

func (a Decimal) mul(b Decimal) Decimal {
	f := new(big.Float).SetPrec(a.precBits)
	f.Mul(&a.valor, &b.valor)

	return Decimal{
		*f,
		a.precBits,
	}
}

func (a Decimal) div(b Decimal) Decimal {
	f := new(big.Float).SetPrec(a.precBits)
	f.Quo(&a.valor, &b.valor)

	return Decimal{
		*f,
		a.precBits,
	}
}

func NewDecimal(value any) Decimal {
	f := new(big.Float).SetPrec(precBits)

	if v, ok := value.(float64); ok {
		f.SetFloat64(v)
	} else if v, ok := value.(string); ok {
		_, _, err := f.Parse(v, 10)
		if err != nil {
			panic(err)
		}
	} else if v, ok := value.(int); ok {
		f.SetInt64(int64(v))
	} else {
		panic("tipo não suportado")
	}

	return Decimal{
		valor:    *f,
		precBits: precBits,
	}
}

func (a Decimal) String() string {
	return a.valor.Text('g', -1)
}

func (a Decimal) exp() Decimal {
	if a.valor.Cmp(&ZEROBig) == 0 {
		return getOne(a.precBits)
	}

	p := a.precBits

	half := new(big.Float).SetPrec(p).SetFloat64(0.5)

	// Calcula quantas reduções são necessárias.
	abs := new(big.Float).SetPrec(p)
	abs.Abs(&a.valor)

	mant := new(big.Float).SetPrec(p)
	e := abs.MantExp(mant)

	k := e
	if mant.Cmp(half) > 0 {
		k++
	}
	if k < 0 {
		k = 0
	}

	// r = x / 2^k
	r := new(big.Float).SetPrec(p)
	r.SetMantExp(&a.valor, -k)

	// Série de Taylor:
	// exp(r) = 1 + r + r²/2! + r³/3! + ...
	sum := new(big.Float).SetPrec(p).SetInt64(1)
	term := new(big.Float).SetPrec(p).SetInt64(1)

	divisor := new(big.Float).SetPrec(p)
	next := new(big.Float).SetPrec(p)

	for n := int64(1); ; n++ {
		divisor.SetInt64(n)

		term.Mul(term, r)
		term.Quo(term, divisor)

		next.Add(sum, term)

		// Quando a soma não muda mais na precisão disponível,
		// os termos seguintes não alteram o resultado arredondado.
		if next.Cmp(sum) == 0 {
			break
		}

		sum.Set(next)
	}

	// Reconstrói exp(x) através de k quadraturas.
	for i := 0; i < k; i++ {
		sum.Mul(sum, sum)
	}

	return Decimal{
		valor:    *sum,
		precBits: p,
	}
}

func (a Decimal) ln() Decimal {
	if a.valor.Cmp(&ZEROBig) <= 0 {
		panic("ln(x) para x <= 0 não é definido")
	}
	if a.valor.Cmp(&ONEBig) == 0 {
		return getZero(a.precBits)
	}
	p := a.precBits

	// Chute inicial usando float64.
	mant := new(big.Float).SetPrec(p)
	exp := a.valor.MantExp(mant)

	m64, _ := mant.Float64()

	guess := math.Log(m64) + float64(exp)*math.Ln2

	y := new(big.Float).
		SetPrec(p).
		SetFloat64(guess)

	//one := new(big.Float).SetPrec(p).SetInt64(1)

	expY := new(big.Float).SetPrec(p)
	numerator := new(big.Float).SetPrec(p)
	correction := new(big.Float).SetPrec(p)
	next := new(big.Float).SetPrec(p)

	tolerance := new(big.Float).SetPrec(p).SetMantExp(new(big.Float).SetPrec(p).SetInt64(1), -int(p))
	tolerance = tolerance.Mul(tolerance, &TENBig)

	for i := 0; ; i++ {
		expResult := (Decimal{valor: *y, precBits: p}).exp()
		expY.Set(&expResult.valor)

		numerator.Sub(&a.valor, expY)
		correction.Quo(numerator, expY)
		next.Add(y, correction)

		diff := new(big.Float).SetPrec(p)
		diff.Sub(next, y)
		diff.Abs(diff)

		if diff.Cmp(tolerance) <= 0 {
			y.Set(next)
			break
		}

		//fmt.Println(y, next)
		y.Set(next)
	}

	return Decimal{
		valor:    *y,
		precBits: p,
	}
}

func (a Decimal) sin() Decimal {
	p := a.precisionForSin()

	// π com a precisão necessária
	pi := new(big.Float).SetPrec(p)
	pi.Parse(PI, 10)

	halfPi := new(big.Float).SetPrec(p)
	halfPi.Quo(pi, new(big.Float).SetPrec(p).SetInt64(2))

	twoPi := new(big.Float).SetPrec(p)
	twoPi.Mul(pi, new(big.Float).SetPrec(p).SetInt64(2))

	// Redução do argumento
	x := new(big.Float).SetPrec(p).Set(&a.valor)

	Sinal := x.Sign() >= 0
	x.Abs(x)

	q := new(big.Float).SetPrec(p)
	q.Quo(x, pi)

	qInt, _ := q.Int(nil)

	frac := new(big.Float).SetPrec(p)
	frac.Sub(q, new(big.Float).SetPrec(p).SetInt(qInt))

	half := new(big.Float).SetPrec(p).SetFloat64(0.5)
	if frac.Cmp(half) >= 0 {
		qInt.Add(qInt, big.NewInt(1))
	}

	offset := new(big.Float).SetPrec(p)
	offset.SetInt(qInt)
	offset.Mul(offset, pi)

	x.Sub(x, offset)

	// Série de Taylor
	sum := new(big.Float).SetPrec(p).Set(x)
	term := new(big.Float).SetPrec(p).Set(x)

	xSquared := new(big.Float).SetPrec(p)
	xSquared.Mul(x, x)

	numerator := new(big.Float).SetPrec(p)
	denominator := new(big.Float).SetPrec(p)
	next := new(big.Float).SetPrec(p)

	var IterationMax int64 = 100
	//Aproximadamente 1121 bits de precisão no máximo, o cálculo é por:
	//floor(log2((2k + 1)! - (2k + 1) * log2(pi / 2))
	//Para k = 100

	for n := int64(1); n < IterationMax; n++ {
		numerator.Mul(term, xSquared)
		numerator.Neg(numerator)

		denominator.SetInt64((2 * n) * (2*n + 1))

		term.Quo(numerator, denominator)

		next.Add(sum, term)

		if next.Cmp(sum) == 0 {
			//fmt.Println("Termos totais:", n)
			break
		}

		sum.Set(next)
	}
	if qInt.Bit(0) == 1 {
		sum.Neg(sum)
	}
	if !Sinal {
		sum.Neg(sum)
	}
	return Decimal{
		valor:    *sum.SetPrec(a.precBits),
		precBits: a.precBits,
	}
}

func (a Decimal) cos() Decimal {
	p := a.precisionForSin()

	// π com a precisão necessária
	pi := new(big.Float).SetPrec(p)
	pi.Parse(PI, 10)

	halfPi := new(big.Float).SetPrec(p)
	halfPi.Quo(pi, new(big.Float).SetPrec(p).SetInt64(2))

	twoPi := new(big.Float).SetPrec(p)
	twoPi.Mul(pi, new(big.Float).SetPrec(p).SetInt64(2))

	// Redução do argumento
	x := new(big.Float).SetPrec(p).Set(&a.valor)

	for x.Cmp(halfPi) > 0 {
		x.Sub(x, twoPi)
	}

	negativeHalfPi := new(big.Float).SetPrec(p)
	negativeHalfPi.Neg(halfPi)

	for x.Cmp(negativeHalfPi) < 0 {
		x.Add(x, twoPi)
	}

	// Série de Taylor
	sum := new(big.Float).SetPrec(p).SetInt64(1)
	term := new(big.Float).SetPrec(p).SetInt64(1)

	xSquared := new(big.Float).SetPrec(p)
	xSquared.Mul(x, x)

	numerator := new(big.Float).SetPrec(p)
	denominator := new(big.Float).SetPrec(p)
	next := new(big.Float).SetPrec(p)

	for n := int64(1); ; n++ {
		numerator.Mul(term, xSquared)
		numerator.Neg(numerator)

		denominator.SetInt64((2 * n) * (2*n - 1))

		term.Quo(numerator, denominator)

		next.Add(sum, term)

		if next.Cmp(sum) == 0 {
			fmt.Println("Termos totais:", n)
			break
		}

		sum.Set(next)
	}

	return Decimal{
		valor:    *sum.SetPrec(a.precBits),
		precBits: a.precBits,
	}
}

func (a Decimal) tan() Decimal {
	p := a.precBits + 64

	// Copia o valor para não modificar a entrada.
	x := new(big.Float).SetPrec(p).Set(&a.valor)

	negative := x.Sign() < 0
	x.Abs(x)

	piDecimal := NewDecimal(PI)

	// π e π/2.
	pi := new(big.Float).SetPrec(p)
	pi.Set(&piDecimal.valor)

	halfPi := new(big.Float).SetPrec(p)
	halfPi.Quo(pi, new(big.Float).SetPrec(p).SetInt64(2))

	// Redução: r = x - round(x/π)*π.
	q := new(big.Float).SetPrec(p)
	q.Quo(x, pi)

	k, _ := q.Int(nil)

	frac := new(big.Float).SetPrec(p)
	frac.Sub(q, new(big.Float).SetPrec(p).SetInt(k))

	half := new(big.Float).SetPrec(p).SetFloat64(0.5)

	if frac.Cmp(half) >= 0 {
		k.Add(k, big.NewInt(1))
	}

	kFloat := new(big.Float).SetPrec(p).SetInt(k)

	offset := new(big.Float).SetPrec(p)
	offset.Mul(kFloat, pi)

	x.Sub(x, offset)

	// Agora x está em [-π/2, π/2].
	reducedNegative := x.Sign() < 0
	x.Abs(x)

	// tan(0) = 0.
	if x.Sign() == 0 {
		return Decimal{
			valor:    *new(big.Float).SetPrec(p),
			precBits: p,
		}
	}

	var result *big.Float

	// Região próxima dos polos: usa π/2 - |r|.
	if x.Cmp(new(big.Float).SetPrec(p).Quo(
		halfPi,
		new(big.Float).SetPrec(p).SetInt64(2),
	)) > 0 {

		epsilon := new(big.Float).SetPrec(p)
		epsilon.Sub(halfPi, x)

		// tan(r) = cos(epsilon) / sin(epsilon).
		s := (Decimal{valor: *epsilon, precBits: p}).sin()
		c := (Decimal{valor: *epsilon, precBits: p}).cos()

		if s.valor.Sign() == 0 {
			panic("tan: singularidade")
		}

		result = new(big.Float).SetPrec(p)
		result.Quo(&c.valor, &s.valor)

	} else {
		// Região central: sin(r) / cos(r).
		s := (Decimal{valor: *x, precBits: p}).sin()
		c := (Decimal{valor: *x, precBits: p}).cos()

		if c.valor.Sign() == 0 {
			panic("tan: singularidade")
		}

		result = new(big.Float).SetPrec(p)
		result.Quo(&s.valor, &c.valor)
	}

	// tan é ímpar. A redução também pode ter invertido o sinal.
	if negative != reducedNegative {
		result.Neg(result)
	}

	return Decimal{
		valor:    *result,
		precBits: p,
	}
}

func (a Decimal) precisionForSin() uint {
	p := a.precBits
	mant := new(big.Float).SetPrec(p)
	exp := a.valor.MantExp(mant)

	e10 := float64(exp) * math.Log10(2)
	s10 := float64(p) * math.Log10(2)

	extra := uint(math.Ceil((math.Max(e10, s10) + 14) * math.Log2(10)))
	return p + extra
	//Eu peguei isso do Decimal.js, e funciona
}

func (a Decimal) atan() Decimal {
	p := a.precBits

	x := new(big.Float).SetPrec(p).Set(&a.valor)

	negative := x.Sign() < 0
	x.Abs(x)

	one := new(big.Float).SetPrec(p).SetInt64(1)
	two := new(big.Float).SetPrec(p).SetInt64(2)

	// Casos especiais
	if x.Sign() == 0 {
		return Decimal{
			valor:    *new(big.Float).SetPrec(p),
			precBits: p,
		}
	}

	// Constantes
	pi := NewDecimal(PI)
	pi.valor.SetPrec(p)

	halfPi := new(big.Float).SetPrec(p)
	halfPi.Quo(&pi.valor, two)

	reciprocal := false

	// atan(x) = pi/2 - atan(1/x), para x > 1
	if x.Cmp(one) > 0 {
		x.Quo(one, x)
		reciprocal = true
	}

	// atan(x) = 2*atan(x / (1 + sqrt(1+x²)))
	xSquared := new(big.Float).SetPrec(p)
	xSquared.Mul(x, x)

	rootArg := new(big.Float).SetPrec(p)
	rootArg.Add(xSquared, one)

	root := new(big.Float).SetPrec(p)
	root.Sqrt(rootArg)

	denominator := new(big.Float).SetPrec(p)
	denominator.Add(root, one)

	x.Quo(x, denominator)

	// Série de Taylor
	sum := new(big.Float).SetPrec(p).Set(x)
	term := new(big.Float).SetPrec(p).Set(x)

	xSquared.Mul(x, x)

	numerator := new(big.Float).SetPrec(p)
	divisor := new(big.Float).SetPrec(p)
	next := new(big.Float).SetPrec(p)

	for n := int64(1); ; n++ {
		numerator.SetInt64(-(2*n - 1))
		numerator.Mul(numerator, xSquared)
		numerator.Mul(numerator, term)

		divisor.SetInt64(2*n + 1)

		term.Quo(numerator, divisor)

		next.Add(sum, term)

		if next.Cmp(sum) == 0 {
			fmt.Println("Termos: ", n)
			break
		}

		sum.Set(next)
	}

	// Reconstrução
	sum.Mul(sum, two)

	if reciprocal {
		sum.Sub(halfPi, sum)
	}

	if negative {
		sum.Neg(sum)
	}

	return Decimal{
		valor:    *sum.SetPrec(p),
		precBits: p,
	}
}

func (a Decimal) asin() Decimal {
	p := a.precBits

	x := new(big.Float).SetPrec(p).Set(&a.valor)

	//one := new(big.Float).SetPrec(p).SetInt64(1)
	//two := new(big.Float).SetPrec(p).SetInt64(2)

	// Domínio: [-1, 1]
	if x.Cmp(&ONEBig) > 0 || x.Cmp(new(big.Float).SetPrec(p).SetInt64(-1)) < 0 {
		panic("asin(x) fora do intervalo -1 <= x <= 1 é indefinido")
	}

	// asin(0) = 0
	if x.Sign() == 0 {
		return Decimal{
			valor:    *new(big.Float).SetPrec(p),
			precBits: p,
		}
	}

	// asin(1) = pi/2
	if x.Cmp(&ONEBig) == 0 {
		pi := NewDecimal(PI)
		result := new(big.Float).SetPrec(p)
		result.Quo(&pi.valor, &TWOBig)

		return Decimal{
			valor:    *result,
			precBits: p,
		}
	}

	// asin(-1) = -pi/2
	//minusOne := new(big.Float).SetPrec(p).SetInt64(-1)
	if x.Cmp(&MINUS_ONEBig) == 0 {
		pi := NewDecimal(PI)
		result := new(big.Float).SetPrec(p)
		result.Quo(&pi.valor, &TWOBig)
		result.Neg(result)

		return Decimal{
			valor:    *result,
			precBits: p,
		}
	}

	// x²
	xSquared := new(big.Float).SetPrec(p)
	xSquared.Mul(x, x)

	// 1 - x²
	radicand := new(big.Float).SetPrec(p)
	radicand.Sub(&ONEBig, xSquared)

	// sqrt(1 - x²)
	root := new(big.Float).SetPrec(p)
	root.Sqrt(radicand)

	// 1 + sqrt(1 - x²)
	denominator := new(big.Float).SetPrec(p)
	denominator.Add(&ONEBig, root)

	// x / (1 + sqrt(1 - x²))
	argument := new(big.Float).SetPrec(p)
	argument.Quo(x, denominator)

	// 2 * atan(argument)
	result := (Decimal{
		valor:    *argument,
		precBits: p,
	}).atan()

	result.valor.Mul(&result.valor, &TWOBig)

	return result
}

func (a Decimal) acos() Decimal {
	p := a.precBits

	halfPi := NewDecimal(PI)
	halfPi.valor.SetPrec(p)
	halfPi.valor.Quo(&halfPi.valor, new(big.Float).SetPrec(p).SetInt64(2))

	result := a.asin()
	result.valor.Sub(&halfPi.valor, &result.valor)

	return result
}

func (a Decimal) pow(b Decimal) Decimal {
	p := a.precBits

	// x^y = exp(y * ln(x))

	if a.valor.Cmp(&ZEROBig) == 0 {
		if b.valor.Cmp(&ZEROBig) > 0 {
			return getZero(a.precBits)
		}
		panic("0^n para n <= 0 é indefinido")
	}

	if a.valor.Cmp(&ZEROBig) < 0 {
		if !b.isInteger() {
			panic("pow: base negativa com expoente não-inteiro é indefinido (use nrt para raízes)")
		}
		log := a.mul(MINUS_ONE).ln()

		exponent := new(big.Float).SetPrec(p)
		exponent.Mul(&log.valor, &b.valor)

		result := (Decimal{
			valor:    *exponent,
			precBits: p,
		}).exp()

		//(-a) ** n
		if b.isImpar() {
			return result.mul(MINUS_ONE)
		}
		return result
	}

	log := a.ln()

	exponent := new(big.Float).SetPrec(p)
	exponent.Mul(&log.valor, &b.valor)

	result := (Decimal{
		valor:    *exponent,
		precBits: p,
	}).exp()

	return result
}

func (a Decimal) sinh() Decimal {
	if a.valor.Cmp(&ZEROBig) == 0 {
		return getZero(a.precBits)
	}

	positive := a.expm1()
	negative := a.mul(MINUS_ONE).expm1()

	return positive.sub(negative).div(TWO)
}

func (a Decimal) cosh() Decimal {
	if a.valor.Cmp(&ONEBig) == 0 {
		return getOne(a.precBits)
	}
	positive := a.expm1()
	negative := a.mul(MINUS_ONE).expm1()

	return positive.add(negative).div(TWO).add(ONE)
}

func (a Decimal) asinh() Decimal {
	p := a.precBits

	if a.valor.Sign() == 0 {
		return getZero(p)
	}

	extra := 0

	if a.valor.Sign() < 0 {
		absX := new(big.Float).SetPrec(p).Abs(&a.valor)
		e := absX.MantExp(nil)

		if e > 0 {
			extra = e + 1
		}
	}

	internalPrec := p + uint(extra)

	x := new(big.Float).SetPrec(internalPrec).Set(&a.valor)

	x2 := new(big.Float).SetPrec(internalPrec).Mul(x, x)
	inside := new(big.Float).SetPrec(internalPrec).Add(
		x2,
		new(big.Float).SetPrec(internalPrec).SetInt64(1),
	)

	root := new(big.Float).SetPrec(internalPrec).Sqrt(inside)

	result := new(big.Float).SetPrec(internalPrec).Add(x, root)

	lnResult := Decimal{
		valor:    *result,
		precBits: internalPrec,
	}.ln()

	lnResult.valor.SetPrec(p)
	lnResult.precBits = p

	return lnResult
}

func (a Decimal) acosh() Decimal {
	p := a.precBits

	one := getOne(p)

	if a.valor.Cmp(&one.valor) < 0 {
		panic("acosh: domain error")
	}

	if a.valor.Cmp(&one.valor) == 0 {
		return getZero(p)
	}

	x := new(big.Float).SetPrec(p).Set(&a.valor)

	x2 := new(big.Float).SetPrec(p).Mul(x, x)

	inside := new(big.Float).SetPrec(p).Sub(
		x2,
		new(big.Float).SetPrec(p).SetInt64(1),
	)

	root := new(big.Float).SetPrec(p).Sqrt(inside)

	result := new(big.Float).SetPrec(p).Add(x, root)

	lnResult := Decimal{
		valor:    *result,
		precBits: p,
	}.ln()

	lnResult.valor.SetPrec(p)
	lnResult.precBits = p

	return lnResult
}

func (a Decimal) atanh() Decimal {
	p := a.precBits

	if a.valor.Sign() == 0 {
		return getZero(p)
	}

	one := getOne(p)

	abs := new(big.Float).SetPrec(p).Abs(&a.valor)

	if abs.Cmp(&one.valor) >= 0 {
		panic("atanh: domain error")
	}

	numerator := a.mul(TWO)
	denominator := one.sub(a)

	fraction := numerator.div(denominator)
	result := one.add(fraction).ln()

	return result.div(TWO)
}

func (a Decimal) atan2(x Decimal) Decimal {
	p := a.precBits

	pi := NewDecimal(PI)
	halfPi := pi.div(TWO)

	// x = 0
	if x.valor.Sign() == 0 {
		if a.valor.Sign() == 0 {
			return getZero(p)
		}

		if a.valor.Sign() > 0 {
			return halfPi
		}

		return halfPi.mul(MINUS_ONE)
	}

	// x > 0
	if x.valor.Sign() > 0 {
		return a.div(x).atan()
	}

	// x < 0
	angle := a.div(x).atan()

	if a.valor.Sign() >= 0 {
		return angle.add(pi)
	}

	return angle.sub(pi)
}

func (a Decimal) nrt2(b Decimal, c Decimal) Decimal {
	if a.valor.Cmp(&ONEBig) == 0 {
		return getOne(a.precBits)
	}

	if !b.isInteger() || !c.isInteger() || c.valor.Sign() == 0 {
		panic("expoente deve ser uma fração de inteiros com denominador não nulo")
	}

	negative := a.valor.Sign() < 0

	// Extrai numerador e denominador.
	numerator, _ := b.valor.Int(nil)
	denominator, _ := c.valor.Int(nil)

	// Normaliza o sinal do denominador.
	if denominator.Sign() < 0 {
		numerator.Neg(numerator)
		denominator.Neg(denominator)
	}

	// Reduz a fração pelo MDC.
	gcd := new(big.Int).GCD(nil, nil, numerator, denominator)
	numerator.Quo(numerator, gcd)
	denominator.Quo(denominator, gcd)

	// Base negativa exige denominador ímpar.
	if negative && denominator.Bit(0) == 0 {
		panic("raiz real de base negativa exige denominador ímpar")
	}

	// Base zero.
	if a.valor.Sign() == 0 {
		if numerator.Sign() > 0 {
			return getZero(a.precBits)
		}
		panic("zero elevado a expoente não positivo é indefinido")
	}

	// Calcula a magnitude.
	if negative {
		a = a.mul(MINUS_ONE)
	}

	numDec := Decimal{valor: *new(big.Float).SetPrec(a.precBits).SetInt(numerator), precBits: a.precBits}
	denDec := Decimal{valor: *new(big.Float).SetPrec(a.precBits).SetInt(denominator), precBits: a.precBits}

	result := a.ln().mul(numDec).div(denDec).exp()

	// O sinal depende da paridade do numerador reduzido.
	if negative && new(big.Int).Abs(numerator).Bit(0) == 1 {
		return result.mul(MINUS_ONE)
	}

	return result
}

func (a Decimal) expm1() Decimal {
	p := a.precBits

	if a.valor.Sign() == 0 {
		return Decimal{
			valor:    *new(big.Float).SetPrec(p),
			precBits: p,
		}
	}

	e := a.valor.MantExp(nil)

	extra := 0
	if e < 1 {
		extra = 1 - e
	}

	internalPrec := p + uint(extra)

	x := new(big.Float).SetPrec(internalPrec).Set(&a.valor)

	result := Decimal{
		valor:    *x,
		precBits: internalPrec,
	}.exp().sub(getOne(internalPrec))

	result.valor.SetPrec(p)
	result.precBits = p

	return result
}

func (a Decimal) nrt(b Decimal) Decimal {
	return a.nrt2(getOne(a.precBits), b)
}

func (a Decimal) isInteger() bool {
	i, _ := a.valor.Int(nil)
	f := new(big.Float).SetPrec(a.precBits).SetInt(i)
	return f.Cmp(&a.valor) == 0
}

func (a Decimal) isPar() bool {
	i, _ := a.valor.Int(nil)
	return i.Bit(0) == 0
}

func (a Decimal) isImpar() bool {
	i, _ := a.valor.Int(nil)
	return i.Bit(0) == 1
}

var ZERO = NewDecimal(0)
var ONE = NewDecimal(1)
var TWO = NewDecimal(2)
var MINUS_ONE = NewDecimal(-1)
var TEN = NewDecimal(10)

var ONEBig = ONE.valor
var ZEROBig = ZERO.valor
var MINUS_ONEBig = MINUS_ONE.valor
var TWOBig = TWO.valor
var TENBig = TEN.valor

func getOne(bits uint) Decimal {
	return Decimal{
		valor:    *new(big.Float).SetPrec(bits).SetInt64(1),
		precBits: bits,
	}
}

func getZero(bits uint) Decimal {
	return Decimal{
		valor:    *new(big.Float).SetPrec(bits).SetInt64(0),
		precBits: bits,
	}
}

// Pi (2048 resenhaxxx)
var PI = "3.1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679821480865132823066470938446095505822317253594081284811174502841027019385211055596446229489549303819644288109756659334461284756482337867831652712019091456485669234603486104543266482133936072602491412737245870066063155881748815209209628292540917153643678925903600113305305488204665213841469519415116094330572703657595919530921861173819326117931051185480744623799627495673518857527248912279381830119491298336733624406566430860213949463952247371907021798609437027705392171762931767523846748184676694051320005681271452635608277857713427577896091736371787214684409012249534301465495853710507922796892589235420199561121290219608640344181598136297747713099605187072113499999983729780499510597317328160963185950244594553469083026425223082533446850352619311881710100031378387528865875332083814206171776691473035982534904287554687311595628638823537875937519577818577805321712268066130019278766111959092164201989380952572010654858632788659361533818279682303019520353018529689957736225994138912497217752834791315155748572424541506959508295331168617278558890750983817546374649393192550604009277016711390098488240128583616035637076601047101819429555961989467678374494482553797747268471040475346462080466842590694912933136770289891521047521620569660240580381501935112533824300355876402474964732639141992726042699227967823547816360093417216412199245863150302861829745557067498385054945885869269956909272107975093029553211653449872027559602364806654991198818347977535663698074265425278625518184175746728909777727938000816470600161452491921732172147723501414419735685481613611573525521334757418494684385233239073941433345477624168625189835694855620992192221842725502542568876717904946016534668049886272327917860857843838279679766814541009538837863609506800642251252051173929848960841284886269456042419652850222106611863067442786220391949450471237137869609563643719172874677646575739624138908658326459958133904780275900994657640789512694683983525957098258226205224894"
