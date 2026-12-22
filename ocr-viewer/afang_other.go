//go:build !windows

package main

import (
	"context"
	"errors"

	"github.com/egoist/mygo/ui"
)

type activeChrome struct{}

func (a *app) setJobChrome(bool) { a.problem.Set("Afang cần Windows và Chrome") }
func (*app) geminiMenu(menu *ui.Menu) {
	menu.Item("Afang cần Windows và Chrome").Disabled(true)
}
func (*app) webSender(webSettings, webReport) sendSheet {
	return func(context.Context, []byte, string) ([]byte, error) {
		return nil, errors.New("kết nối Afang cần Windows và Chrome")
	}
}
