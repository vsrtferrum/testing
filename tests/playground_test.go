package tests

import (
	"regexp"
	"testing"

	"github.com/mxschmitt/playwright-go"

	"mipt-web-ui-tests/internal/pages"
)

func TestPlayground(t *testing.T) {
	browser := newBrowser(t)

	t.Run("DynamicID", func(t *testing.T) {
		page := pages.NewDynamicID(newPage(t, browser))
		requireNoError(t, "open Dynamic ID", page.Open())

		button := playwright.NewPlaywrightAssertions().Locator(page.Button)
		nonEmptyID := regexp.MustCompile(`\S+`)
		requireNoError(t, "check initial button ID", button.ToHaveAttribute("id", nonEmptyID))
		initialID, err := page.Button.GetAttribute("id")
		requireNoError(t, "read initial button ID", err)
		requireNoError(t, "click button before reload", page.Button.Click())
		requireNoError(t, "check focus before reload", button.ToBeFocused())

		requireNoError(t, "reload Dynamic ID", page.Reload())
		requireNoError(t, "check new button ID", button.ToHaveAttribute("id", nonEmptyID))
		reloadedID, err := page.Button.GetAttribute("id")
		requireNoError(t, "read new button ID", err)
		if reloadedID == initialID {
			t.Fatalf("button ID stayed %q after reload", initialID)
		}
		requireNoError(t, "click button after reload", page.Button.Click())
		requireNoError(t, "check focus after reload", button.ToBeFocused())
	})

	t.Run("TextInput", func(t *testing.T) {
		page := pages.NewTextInput(newPage(t, browser))
		requireNoError(t, "open Text Input", page.Open())

		const newName = "New button name"
		button := playwright.NewPlaywrightAssertions().Locator(page.RenameButton)
		requireNoError(t, "check original button name", button.Not().ToHaveAccessibleName(newName))
		requireNoError(t, "rename button", page.RenameTo(newName))
		requireNoError(t, "check updated button name", button.ToHaveAccessibleName(newName))
	})

	t.Run("AJAXData", func(t *testing.T) {
		page := pages.NewAJAXData(newPage(t, browser))
		requireNoError(t, "open AJAX Data", page.Open())

		message := playwright.NewPlaywrightAssertions().Locator(page.Message)
		requireNoError(t, "check initial absence of message", message.ToHaveCount(0))
		requireNoError(t, "request AJAX data", page.RequestData())
		requireNoError(t, "wait for AJAX result", message.ToHaveText(
			"Data loaded with AJAX get request.",
			playwright.LocatorAssertionsToHaveTextOptions{Timeout: playwright.Float(30_000)},
		))
		requireNoError(t, "check AJAX result visibility", message.ToBeVisible())
		requireNoError(t, "click AJAX result", page.Message.Click())
	})
}
