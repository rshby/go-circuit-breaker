package midtrans

type CheckPaymentResponse struct {
	MaskedCard             string `json:"masked_card"`
	ApprovalCode           string `json:"approval_code"`
	Bank                   string `json:"bank"`
	Eci                    string `json:"eci"`
	ChannelResponseCode    string `json:"channel_response_code"`
	ChannelResponseMessage string `json:"channel_response_message"`
	TransactionTime        string `json:"transaction_time"`
	GrossAmount            string `json:"gross_amount"`
	Currency               string `json:"currency"`
	OrderId                string `json:"order_id"`
	PaymentType            string `json:"payment_type"`
	SignatureKey           string `json:"signature_key"`
	StatusCode             string `json:"status_code"`
	TransactionId          string `json:"transaction_id"`
	TransactionStatus      string `json:"transaction_status"`
	FraudStatus            string `json:"fraud_status"`
	SettlementTime         string `json:"settlement_time"`
	StatusMessage          string `json:"status_message"`
	MerchantId             string `json:"merchant_id"`
	CardType               string `json:"card_type"`
	ThreeDsVersion         string `json:"three_ds_version"`
	ChallengeCompletion    bool   `json:"challenge_completion"`
}
