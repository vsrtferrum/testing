package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func newBrowser(t *testing.T) playwright.Browser {
	t.Helper()
	driver, err := playwright.Run()
	requireNoError(t, "start Playwright driver", err)
	t.Cleanup(func() {
		if err := driver.Stop(); err != nil {
			t.Errorf("stop Playwright driver: %v", err)
		}
	})

	browser, err := driver.Chromium.Launch()
	requireNoError(t, "launch Chromium", err)
	t.Cleanup(func() {
		if err := browser.Close(); err != nil {
			t.Errorf("close Chromium: %v", err)
		}
	})
	return browser
}

func newPage(t *testing.T, browser playwright.Browser) playwright.Page {
	t.Helper()
	baseURL := os.Getenv("PLAYGROUND_BASE_URL")
	if baseURL == "" {
		baseURL = "http://www.uitestingplayground.com"
	}

	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		BaseURL: playwright.String(baseURL),
	})
	requireNoError(t, "create browser context", err)
	t.Cleanup(func() {
		if err := context.Close(); err != nil {
			t.Errorf("close browser context: %v", err)
		}
	})
	context.SetDefaultNavigationTimeout(25_000)
	context.SetDefaultTimeout(10_000)

	page, err := context.NewPage()
	requireNoError(t, "create browser page", err)
	requireNoError(t, "start tracing", context.Tracing().Start(playwright.TracingStartOptions{
		Screenshots: playwright.Bool(true),
		Snapshots:   playwright.Bool(true),
	}))
	t.Cleanup(func() {
		var tracePath []string
		if t.Failed() {
			artifacts := filepath.Join("..", "test-results", filepath.FromSlash(t.Name()))
			tracePath = []string{filepath.Join(artifacts, "trace.zip")}
			if _, err := page.Screenshot(playwright.PageScreenshotOptions{
				Path: playwright.String(filepath.Join(artifacts, "failure.png")),
			}); err != nil {
				t.Logf("save failure screenshot: %v", err)
			}
		}
		if err := context.Tracing().Stop(tracePath...); err != nil {
			t.Errorf("stop tracing: %v", err)
		}
	})
	return page
}

func requireNoError(t *testing.T, step string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", step, err)
	}
}
