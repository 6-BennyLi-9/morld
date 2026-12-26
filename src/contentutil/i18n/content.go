package i18n

import (
	"fmt"
)

type BundleContent struct {
	key BundleKey
}

func FromGroup(group, content string) BundleContent {
	return BundleContent{
		key: BundleKey(fmt.Sprintf("%s.%s", group, content)),
	}
}

func FromKey(key string) BundleContent {
	return BundleContent{
		key: BundleKey(fmt.Sprintf("%s", key)),
	}
}

func (def BundleContent) Content(content string) BundleKey {
	return BundleKey(string(def.key) + "." + content)
}
