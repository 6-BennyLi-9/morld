package utils

type Generator[T any] interface {
	GenerateNxt() T
}
