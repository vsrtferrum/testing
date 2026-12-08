package tests

import (
	"fmt"
	"net/http"
	"testing"

	"pizza-api-tests/internal/fixtures"
	"pizza-api-tests/internal/pizza"

	"github.com/google/uuid"
	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func TestOrders(t *testing.T) {
	for _, tc := range []struct{ postcode, zone string }{
		{"1012", "CENTER"}, {"1101", "CENTER"}, {"2000", "OUTSKIRTS"},
	} {
		name := fmt.Sprintf("Заказ на 64 EUR для индекса %s получает зону %s", tc.postcode, tc.zone)
		scenario(t, name, func(t provider.T, api pizza.Client) {
			address, items := fixtures.Order(tc.postcode)
			res, err := api.CreateOrder(fixtures.Payload(address, items))
			created := expectJSON[object](t, res, err, http.StatusCreated, "order")
			id := created["id"].(string)
			t.Assert().Equal("/orders/"+id, res.Header.Get("Location"))

			expected := object{
				"id": id, "status": "CREATED", "currency": "EUR", "totalAmount": fixtures.Total,
				"deliveryZone": tc.zone, "cancellationReason": nil, "address": address,
			}
			expectFields(t, expected, created)
			t.Assert().ElementsMatch(items, created["items"])

			res, err = api.Order(id)
			saved := expectJSON[object](t, res, err, http.StatusOK, "order")
			expectFields(t, expected, saved)
			t.Assert().ElementsMatch(items, saved["items"])
		})
	}

	scenario(t, "В списке есть сводка созданного заказа", func(t provider.T, api pizza.Client) {
		created := createOrder(t, api)
		res, err := api.Orders()
		summaries := expectJSON[[]any](t, res, err, http.StatusOK, "orders")
		var matching []object
		for _, item := range summaries {
			summary := item.(object)
			if summary["id"] == created["id"] {
				matching = append(matching, summary)
			}
		}
		t.Require().Len(matching, 1)
		expectFields(t, object{
			"id": created["id"], "status": "CREATED", "currency": "EUR",
			"totalAmount": fixtures.Total, "deliveryZone": "CENTER",
		}, matching[0])
	})

	for _, tc := range fixtures.InvalidOrders {
		scenario(t, "Создание отклонено - "+tc.Title, func(t provider.T, api pizza.Client) {
			address, items := fixtures.Order("1012")
			tc.Change(address, &items)
			res, err := api.CreateOrder(fixtures.Payload(address, items))
			expectError(t, res, err, http.StatusBadRequest, "/orders", "(?i)"+tc.Message)
		})
	}

	scenario(t, "Чтение неизвестного заказа возвращает 404", func(t provider.T, api pizza.Client) {
		id := uuid.NewString()
		res, err := api.Order(id)
		expectError(t, res, err, http.StatusNotFound, "/orders/"+id, id)
	})

	scenario(t, "Чтение с некорректным UUID возвращает 400", func(t provider.T, api pizza.Client) {
		res, err := api.Order("invalid-id")
		expectError(t, res, err, http.StatusBadRequest, "/orders/invalid-id", "(?i)parameter")
	})
}
