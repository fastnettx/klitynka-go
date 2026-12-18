// Доступ тестів пакета answercheck_test до порту PHP Mt19937 / Randomizer::getFloat.
package answercheck

// NewMt19937ForTest — PHP new Mt19937($seed).
func NewMt19937ForTest(seed uint32) interface {
	Generate() uint32
	Float01() float64
} {
	return mtForTest{newMt19937(seed)}
}

type mtForTest struct{ m *mt19937 }

func (t mtForTest) Generate() uint32 { return t.m.generate() }

func (t mtForTest) Float01() float64 { return t.m.float01() }
