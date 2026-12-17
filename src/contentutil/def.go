package content

import (
	"fmt"

	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
)

type ContentDef struct {
	Name, Desc i18n.BundleKey
}

func FromGroup(group, content string) ContentDef {
	return ContentDef{
		Name: i18n.BundleKey(fmt.Sprintf("%s.%s.name", group, content)),
		Desc: i18n.BundleKey(fmt.Sprintf("%s.%s.desc", group, content)),
	}
}
