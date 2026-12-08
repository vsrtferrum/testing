package tests

import (
	"net/http"
	"testing"

	"pizza-api-tests/internal/fixtures"
	"pizza-api-tests/internal/pizza"

	"github.com/google/uuid"
	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func TestWorkflow(t *testing.T) {
	scenario(t, "Доска отражает каждый этап от создания до доставки", func(t provider.T, api pizza.Client) {
		address, items := fixtures.Order("1012")
		res, err := api.StartWorkflow(fixtures.Payload(address, items))
		created := expectJSON[object](t, res, err, http.StatusOK, "step")
		id := created["orderId"].(string)

		steps := []struct{ action, command, event, status, next string }{
			{"", "CreateOrder", "OrderCreated", "CREATED", "ReceivePayment"},
			{"payment-received", "ReceivePayment", "PaymentReceived", "PAID", "StartCooking"},
			{"start-cooking", "StartCooking", "CookingStarted", "COOKING", "AssignCourier"},
			{"assign-courier", "AssignCourier", "CourierAssigned", "OUT_FOR_DELIVERY", "DeliverOrder"},
			{"deliver", "DeliverOrder", "OrderDelivered", "DELIVERED", "None"},
		}

		for i, step := range steps {
			t.WithNewStep(step.command, func(_ provider.StepCtx) {
				result := created
				if i > 0 {
					res, err := api.Advance(id, step.action)
					result = expectJSON[object](t, res, err, http.StatusOK, "step")
				}
				expectFields(t, object{
					"orderId": id, "currentStatus": step.status, "executedCommand": step.command,
					"emittedEvent": step.event, "suggestedNextCommand": step.next,
				}, result)
				board := result["board"].(object)
				expectFields(t, object{
					"id": id, "currentStatus": step.status, "nextSuggestedCommand": step.next,
					"totalAmount": fixtures.Total, "currency": "EUR", "deliveryZone": "CENTER",
					"paymentReceived": i >= 1, "cookingStarted": i >= 2, "courierAssigned": i >= 3, "delivered": i >= 4,
				}, board)

				res, err := api.Board(id)
				saved := expectJSON[object](t, res, err, http.StatusOK, "board")
				t.Assert().Equal(board, saved)
			})
		}
	})

	scenario(t, "Доска неизвестного заказа возвращает 404", func(t provider.T, api pizza.Client) {
		id := uuid.NewString()
		res, err := api.Board(id)
		expectError(t, res, err, http.StatusNotFound, "/seminar/workflow/orders/"+id+"/board", id)
	})
}
