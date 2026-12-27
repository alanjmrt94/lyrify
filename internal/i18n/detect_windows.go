//go:build windows

package i18n

import "golang.org/x/sys/windows"

func detectOSLanguagePlatform() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	return localeToUI(langs[0])
}
