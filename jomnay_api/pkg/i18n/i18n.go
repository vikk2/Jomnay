package i18n

import (
	"embed"
	"log"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

//go:embed localize/*.yaml
var files embed.FS

var bundle *goi18n.Bundle

// init loads the en/km/zh message files. call it once in main
func Init() {
	bundle = goi18n.NewBundle(language.English) // English is the fallback
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	for _, name := range []string{"en.yaml", "km.yaml", "zh.yaml"} {
		if _, err := bundle.LoadMessageFileFS(files, "localize/"+name); err != nil {
			log.Fatalf("load i18n file %s: %v", name, err)
		}
	}
}

// bundle returns the loaded message
func Bundle() *goi18n.Bundle {
	return bundle
}

// T translates id into lang (an Accept-Language value like "km" or "km-KH,km;q=0.9").
// It falls back to the id itself if the key is missing.
func T(lang, id string) string {
	msg, err := goi18n.NewLocalizer(bundle, lang).Localize(&goi18n.LocalizeConfig{MessageID: id})
	if err != nil {
		return id
	}
	return msg
}
