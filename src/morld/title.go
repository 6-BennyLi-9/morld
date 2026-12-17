package morld

import (
	"strconv"

	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/rng"
)

func RandTitle(bundle i18n.Bundle) (string, error) {
	x, err := strconv.ParseInt(bundle.T("app.title.count"), 10, 32)
	if err != nil {
		return "ERR", err
	} else {
		random := rng.NewRandomInt(1, int32(x)+1)

		return bundle.T("app.title." + strconv.FormatInt(int64(random.GenerateNxt()), 10)), nil
	}
}
