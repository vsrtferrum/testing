# Web-автотесты для UI Testing Playground

Три браузерных теста на Go с использованием стандартного пакета `testing` и Playwright for Go. Для запуска нужны Go 1.27 или новее и доступ к UI Testing Playground.

```bash
go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 install chromium
go test -count=1 -v ./...
```

Для запуска одного сценария используйте `go test -count=1 -v ./tests -run '^TestPlayground$/^AJAXData$'`. Адрес сайта можно переопределить через переменную окружения `PLAYGROUND_BASE_URL`.

При падении сценария скриншот и трассировка сохраняются в `test-results/TestPlayground/<сценарий>/`. Трассировку можно открыть командой `go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 show-trace путь/к/trace.zip`.

| Задача | Что проверяет тест |
| --- | --- |
| [Dynamic ID](http://www.uitestingplayground.com/dynamicid) | Кнопку можно нажать до и после перезагрузки. Её ID меняется, а локатор по роли и имени находит её в обоих случаях. |
| [Text Input](http://www.uitestingplayground.com/textinput) | После ввода текста и нажатия кнопки её имя совпадает с введённым текстом. |
| [AJAX Data](http://www.uitestingplayground.com/ajax) | До запроса сообщения нет. После запроса тест ждёт появления ожидаемого текста и нажимает на него. Ожидание ограничено 30 секундами. |

В `internal/pages` применяется Page Object Model. Объекты страниц хранят локаторы и действия, а проверки находятся в `tests/playground_test.go`. Фикстура запускает Chromium для всего набора, создаёт изолированный браузерный контекст для каждого сценария и освобождает ресурсы через `t.Cleanup`.
