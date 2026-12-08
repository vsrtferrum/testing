.PHONY: test report report-open

test:
	rm -rf -- allure-results
	ALLURE_OUTPUT_PATH="$(CURDIR)" ALLURE_OUTPUT_FOLDER=allure-results go test -v -count=1 ./...

report:
	allure generate allure-results --clean --name "Pizza Delivery API - Go" -o allure-report

report-open:
	allure open allure-report
