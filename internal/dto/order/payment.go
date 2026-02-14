package order

type CheckPaymentResponse struct {
	OrderID         string `json:"orderId"`
	Status          string `json:"status"`
	SettlementTime  string `json:"settlementTime"`
	TransactionTime string `json:"transactionTime"`
	Amount          string `json:"amount"`
}
