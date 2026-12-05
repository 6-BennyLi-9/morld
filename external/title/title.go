package title

import (
	"strconv"

	"github.com/6-BennyLi-9/morld/internal/i18n"
	"github.com/6-BennyLi-9/morld/internal/rng"
)

func RandTitle(bundle i18n.Bundle) (string, error) {
	x, err := strconv.ParseInt(bundle.T("app.title.count"), 10, 32)
	if err != nil {
		return "ERR", err
	} else {
		rng, err := rng.NewRandomInt(1, int32(x)+1)

		if err != nil {
			return "ERR", err
		} else {
			return bundle.T("app.title." + strconv.FormatInt(int64(rng.GenerateNxt()), 10)), nil
		}
	}
}
