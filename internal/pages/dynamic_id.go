package pages

import "github.com/mxschmitt/playwright-go"

type DynamicID struct {
	page   playwright.Page
	Button playwright.Locator
}

func NewDynamicID(page playwright.Page) DynamicID {
	return DynamicID{
		page: page,
		Button: page.GetByRole(*playwright.AriaRoleButton, playwright.PageGetByRoleOptions{
			Name:  "Button with Dynamic ID",
			Exact: playwright.Bool(true),
		}),
	}
}

func (p DynamicID) Open() error {
	return open(p.page, "/dynamicid")
}

func (p DynamicID) Reload() error {
	_, err := p.page.Reload(playwright.PageReloadOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	return err
}
