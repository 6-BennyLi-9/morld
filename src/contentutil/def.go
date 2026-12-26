package content

import (
	"fmt"

	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
)

type ContentDef struct {
	key i18n.BundleKey
}

func FromGroup(group, content string) ContentDef {
	return ContentDef{
		key: i18n.BundleKey(fmt.Sprintf("%s.%s", group, content)),
	}
}

func FromKey(key string) ContentDef {
	return ContentDef{
		key: i18n.BundleKey(fmt.Sprintf("%s", key)),
	}
}

func (def ContentDef) Content(content string) i18n.BundleKey {
	return i18n.BundleKey(string(def.key) + "." + content)
}
