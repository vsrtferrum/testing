package tests

import (
	"fmt"
	"net/http"
	"testing"

	"pizza-api-tests/internal/pizza"

	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func TestStatus(t *testing.T) {
	scenario(t, "Оплата и начало приготовления сохраняются в заказе", func(t provider.T, api pizza.Client) {
		created := createOrder(t, api)
		id := created["id"].(string)

		for _, status := range []string{"PAID", "COOKING"} {
			res, err := api.ChangeStatus(id, status)
			updated := expectJSON[object](t, res, err, http.StatusOK, "order")
			expectFields(t, object{"id": id, "status": status, "totalAmount": created["totalAmount"]}, updated)

			res, err = api.Order(id)
			saved := expectJSON[object](t, res, err, http.StatusOK, "order")
			t.Assert().Equal(status, saved["status"])
		}
	})

	for _, tc := range []struct {
		target, message string
		code            int
	}{
		{"DELIVERED", "CREATED.*DELIVERED", http.StatusConflict},
		{"UNKNOWN", "(?i)unknown status", http.StatusBadRequest},
	} {
		name := fmt.Sprintf("Переход из CREATED в %s отклонён с кодом %d", tc.target, tc.code)
		scenario(t, name, func(t provider.T, api pizza.Client) {
			id := createOrder(t, api)["id"].(string)
			res, err := api.ChangeStatus(id, tc.target)
			expectError(t, res, err, tc.code, "/orders/"+id+"/status", tc.message)

			res, err = api.Order(id)
			saved := expectJSON[object](t, res, err, http.StatusOK, "order")
			t.Assert().Equal("CREATED", saved["status"])
		})
	}
}
