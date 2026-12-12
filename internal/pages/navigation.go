package pages

import "github.com/mxschmitt/playwright-go"

func open(page playwright.Page, path string) error {
	_, err := page.Goto(path, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	return err
}
