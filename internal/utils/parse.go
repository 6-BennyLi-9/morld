package utils

import "log"

func Parse[T any](x T, e error) T {
	if e != nil {
		log.Fatal(e)
	}

	return x
}

func AssertOk(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
