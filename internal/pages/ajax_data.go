package pages

import "github.com/mxschmitt/playwright-go"

type AJAXData struct {
	page       playwright.Page
	loadButton playwright.Locator
	Message    playwright.Locator
}

func NewAJAXData(page playwright.Page) AJAXData {
	return AJAXData{
		page: page,
		loadButton: page.GetByRole(*playwright.AriaRoleButton, playwright.PageGetByRoleOptions{
			Name:  "Button Triggering AJAX Request",
			Exact: playwright.Bool(true),
		}),
		Message: page.Locator("#content").GetByRole(*playwright.AriaRoleParagraph),
	}
}

func (p AJAXData) Open() error {
	return open(p.page, "/ajax")
}

func (p AJAXData) RequestData() error {
	return p.loadButton.Click()
}
