// Порт PHP Random\Engine\Mt19937 (режим MT_RAND_MT19937) і
// Random\Randomizer::getFloat(0, 1) (IntervalBoundary::ClosedOpen, γ-section)
// з ext/random — щоб точки перевірки CompareExpressionsService збігалися з PHP біт у біт.
package answercheck

const (
	mtN = 624
	mtM = 397
)

// mt19937 — стандартний MT19937 (init_genrand + genrand_int32), як у PHP.
type mt19937 struct {
	state [mtN]uint32
	count int
}

func newMt19937(seed uint32) *mt19937 {
	m := &mt19937{}
	m.state[0] = seed
	for i := uint32(1); i < mtN; i++ {
		prev := m.state[i-1]
		m.state[i] = 1812433253*(prev^(prev>>30)) + i
	}
	m.reload()

	return m
}

func twist(m, u, v uint32) uint32 {
	mix := (u & 0x80000000) | (v & 0x7FFFFFFF)

	return m ^ (mix >> 1) ^ (-(v & 1) & 0x9908b0df)
}

func (m *mt19937) reload() {
	s := &m.state
	for i := 0; i < mtN-mtM; i++ {
		s[i] = twist(s[i+mtM], s[i], s[i+1])
	}
	for i := mtN - mtM; i < mtN-1; i++ {
		s[i] = twist(s[i+mtM-mtN], s[i], s[i+1])
	}
	s[mtN-1] = twist(s[mtM-1], s[mtN-1], s[0])
	m.count = 0
}

func (m *mt19937) generate() uint32 {
	if m.count >= mtN {
		m.reload()
	}
	s1 := m.state[m.count]
	m.count++
	s1 ^= s1 >> 11
	s1 ^= (s1 << 7) & 0x9d2c5680
	s1 ^= (s1 << 15) & 0xefc60000

	return s1 ^ (s1 >> 18)
}

// float01 — Randomizer::getFloat(0, 1). Для [0, 1) γ-section дає
// g = 2^-53, hi = 2^53, k = 1 + php_random_range64(hi - 1) і результат
// 4·(1/4 − (k>>2)·g) − (k&3)·g = (2^53 − k)·2^-53 — точно, без округлень.
// php_random_range64 склеює два 32-бітні виходи (молодший перший), а що
// 2^53 — степінь двійки, бере просто молодші 53 біти.
func (m *mt19937) float01() float64 {
	lo := uint64(m.generate())
	hi := uint64(m.generate())
	k := 1 + ((lo | hi<<32) & (1<<53 - 1))

	return float64(1<<53-k) * (1.0 / (1 << 53))
}
