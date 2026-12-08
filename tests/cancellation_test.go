package tests

import (
	"net/http"
	"strings"
	"testing"

	"pizza-api-tests/internal/pizza"

	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func TestCancellation(t *testing.T) {
	scenario(t, "Повторная отмена с той же причиной сохраняет заказ и возвращает 204", func(t provider.T, api pizza.Client) {
		id := createOrder(t, api)["id"].(string)
		const reason = "Ошибочный адрес"
		for range 2 {
			res, err := api.Cancel(id, reason)
			expectNoContent(t, res, err)
		}
		res, err := api.Order(id)
		saved := expectJSON[object](t, res, err, http.StatusOK, "order")
		expectFields(t, object{"id": id, "status": "CANCELLED", "cancellationReason": reason}, saved)
	})

	scenario(t, "Попытка изменить причину отмены возвращает 409", func(t provider.T, api pizza.Client) {
		id := createOrder(t, api)["id"].(string)
		res, err := api.Cancel(id, "Duplicate order")
		expectNoContent(t, res, err)
		res, err = api.Cancel(id, "Wrong address")
		expectError(t, res, err, http.StatusConflict, "/orders/"+id, "CANCELLED")

		res, err = api.Order(id)
		saved := expectJSON[object](t, res, err, http.StatusOK, "order")
		t.Assert().Equal("Duplicate order", saved["cancellationReason"])
	})

	for _, tc := range []struct{ title, reason string }{
		{"пустая причина", " "}, {"1001 символ", strings.Repeat("a", 1001)},
	} {
		scenario(t, "Отмена отклонена - "+tc.title, func(t provider.T, api pizza.Client) {
			id := createOrder(t, api)["id"].(string)
			res, err := api.Cancel(id, tc.reason)
			expectError(t, res, err, http.StatusBadRequest, "/orders/"+id, "(?i)reason")

			res, err = api.Order(id)
			saved := expectJSON[object](t, res, err, http.StatusOK, "order")
			expectFields(t, object{"status": "CREATED", "cancellationReason": nil}, saved)
		})
	}

	scenario(t, "Причина длиной 1000 символов сохраняется целиком", func(t provider.T, api pizza.Client) {
		id := createOrder(t, api)["id"].(string)
		reason := strings.Repeat("x", 1000)
		res, err := api.Cancel(id, reason)
		expectNoContent(t, res, err)

		res, err = api.Order(id)
		saved := expectJSON[object](t, res, err, http.StatusOK, "order")
		expectFields(t, object{"status": "CANCELLED", "cancellationReason": reason}, saved)
	})

	scenario(t, "После полного удаления чтение и повторное удаление возвращают 404", func(t provider.T, api pizza.Client) {
		id := createOrder(t, api)["id"].(string)
		const reason = "Order entered twice"
		res, err := api.Remove(id, reason)
		expectNoContent(t, res, err)
		res, err = api.Order(id)
		expectError(t, res, err, http.StatusNotFound, "/orders/"+id, id)
		res, err = api.Remove(id, reason)
		expectError(t, res, err, http.StatusNotFound, "/orders/"+id+"/remove", id)
	})
}
