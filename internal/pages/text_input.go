package pages

import (
	"fmt"

	"github.com/mxschmitt/playwright-go"
)

type TextInput struct {
	page         playwright.Page
	nameInput    playwright.Locator
	RenameButton playwright.Locator
}

func NewTextInput(page playwright.Page) TextInput {
	return TextInput{
		page: page,
		nameInput: page.GetByLabel("Set New Button Name", playwright.PageGetByLabelOptions{
			Exact: playwright.Bool(true),
		}),
		RenameButton: page.Locator("#updatingButton"),
	}
}

func (p TextInput) Open() error {
	return open(p.page, "/textinput")
}

func (p TextInput) RenameTo(name string) error {
	if err := p.nameInput.Fill(name); err != nil {
		return fmt.Errorf("fill button name: %w", err)
	}
	return p.RenameButton.Click()
}
