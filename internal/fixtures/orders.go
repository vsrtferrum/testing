package fixtures

type Object = map[string]any

// 1 × 8 EUR + 2 × 10 EUR + 3 × 12 EUR.
const Total = 64.0

func Order(postcode string) (Object, []Object) {
	return Object{
		"city": "Amsterdam", "street": "Damrak", "house": "1", "apartment": "12", "postcode": postcode,
	}, []Object{
		{"name": "Margherita", "size": "SMALL", "qty": 1.0},
		{"name": "Pepperoni", "size": "MEDIUM", "qty": 2.0},
		{"name": "Funghi", "size": "LARGE", "qty": 3.0},
	}
}

func Payload(address Object, items []Object) Object {
	return Object{"address": address, "items": items}
}

type InvalidOrder struct {
	Title   string
	Change  func(address Object, items *[]Object)
	Message string
}

var InvalidOrders = []InvalidOrder{
	{"пустая корзина", func(_ Object, items *[]Object) { *items = []Object{} }, "items"},
	{"не указан город", func(address Object, _ *[]Object) { delete(address, "city") }, "city"},
	{"нулевое количество", func(_ Object, items *[]Object) { (*items)[0]["qty"] = 0 }, "qty"},
	{"неизвестный размер", func(_ Object, items *[]Object) { (*items)[0]["size"] = "XL" }, "size"},
}
