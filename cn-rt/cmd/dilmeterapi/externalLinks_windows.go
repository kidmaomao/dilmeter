//go:build windows

package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

var shellExecuteExternalLink = windows.ShellExecute

// Only the exact built-in help, download and activation links may cross the WebView-to-OS bridge.
// Pass the URL directly to the registered Windows handler, never to a shell.
func openExternalLink(rawURL string) error {
	switch rawURL {
	case "https://www.noginogi.sbs/article/20260724",
		"https://cn.noginogi.sbs/article/20260724",
		"https://gear.noginogi.sbs/downloads/",
		"https://noginogi-downloads.netlify.app/downloads/",
		"tencent://AddContact/?fromId=45&fromSubId=1&subcmd=all&uin=2756229989&website=",
		"https://discord.com/oauth2/authorize?client_id=1582694170059874306&integration_type=1&scope=applications.commands":
	default:
		return errors.New("unsupported external link")
	}
	verb, _ := windows.UTF16PtrFromString("open")
	url, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	if err := shellExecuteExternalLink(0, verb, url, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open external link: %w", err)
	}
	return nil
}
