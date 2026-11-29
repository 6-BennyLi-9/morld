package rng

type RandomGenerator[T any] interface {
	//期望为迭代器模式
	NextRandom() T
	SetSeed(seed uint64)
}
