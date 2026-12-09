package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestLintPunctuation(t *testing.T) {
	Convey("lintPunctuation", t, func() {
		ok := func(lang string, value string) {
			So(lintPunctuation(lang, "key", value), ShouldBeEmpty)
		}
		bad := func(lang string, value string) {
			So(lintPunctuation(lang, "key", value), ShouldNotBeEmpty)
		}

		Convey("ignores markup, template actions, entities and URLs", func() {
			ok("en", `Visit <a class="link" href="https://example.com/a?b=c">https://example.com/a?b=c</a>`)
			ok("en", `Use {{ template "app.name" }} &rarr; Settings`)
			ok("fr", `Ou visitez chrome://<wbr>settings`)
			ok("zh-CN", `访问 chrome://settings/siteData`)
		})

		Convey("skips CLDR territory and language names", func() {
			So(lintPunctuation("zh-HK", "territory-CC", "科科斯 (基林) 群島"), ShouldBeEmpty)
			So(lintPunctuation("ja", "language-zh-HK", "繁體中文(香港)"), ShouldBeEmpty)
		})

		Convey("rejects ASCII double quotes and other locales' quotation marks", func() {
			ok("en", "Select “Apps”")
			bad("en", `Select "Apps"`)
			ok("de", "Wählen Sie „Apps“")
			bad("de", "Wählen Sie «Apps»")
			ok("zh-HK", "包含「@」符號")
			bad("zh-HK", "包含“@”符號")
		})

		Convey("requires quotation marks for every language", func() {
			bad("xx", "Hello")
		})

		Convey("rejects broken characters and backslashes", func() {
			bad("es-ES", "Iniciar sesi??n")
			bad("en", "Broken �")
			bad("zh-CN", `<span class=\"icon\"></span>`)
		})

		Convey("rejects ASCII punctuation in Chinese and Japanese", func() {
			ok("zh-CN", "删除账户后，所有数据将被永久删除。")
			bad("zh-CN", "删除账户后,所有数据将被永久删除。")
			bad("zh-TW", "雙重認證 (2FA)")
			ok("ja", "パスワードを忘れた？")
			bad("ja", "パスワードを忘れた?")
			ok("zh-CN", "{countryName} ({countryCode}) - {ip}")
		})

		Convey("requires no-break spaces in French", func() {
			ok("fr", "Mot de passe oublié\u202f?")
			bad("fr", "Mot de passe oublié ?")
			bad("fr", "Mot de passe oublié?")
			ok("fr", "Raison\u00a0: {reason}")
			bad("fr", "Raison : {reason}")
			ok("fr", "Sélectionnez «\u00a0Apps\u00a0»")
			bad("fr", "Sélectionnez « Apps »")
			ok("fr", "Votre compte {{ template \"app.name\" }}\u00a0:")
			bad("fr", "Votre compte {{ template \"app.name\" }} :")
		})

		Convey("requires opening ¿ and ¡ in Spanish", func() {
			ok("es", "¿Olvidaste tu contraseña?")
			bad("es-419", "Olvidaste tu contraseña?")
			bad("es-ES", "Hola!")
		})

		Convey("requires the Greek question mark", func() {
			ok("el", "Θέλετε να συνδεθείτε;")
			bad("el", "Θέλετε να συνδεθείτε?")
		})
	})
}
