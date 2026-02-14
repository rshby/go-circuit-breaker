package dto

import dtoMidtrans "go-circuit-breaker/internal/dto/midtrans"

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

func (c *CheckPaymentResponse) ToDTOMidtransCheckPaymentResponse() *dtoMidtrans.CheckPaymentResponse {
	return &dtoMidtrans.CheckPaymentResponse{
		MaskedCard:             c.MaskedCard,
		ApprovalCode:           c.ApprovalCode,
		Bank:                   c.Bank,
		Eci:                    c.Eci,
		ChannelResponseCode:    c.ChannelResponseCode,
		ChannelResponseMessage: c.ChannelResponseMessage,
		TransactionTime:        c.TransactionTime,
		GrossAmount:            c.GrossAmount,
		Currency:               c.Currency,
		OrderId:                c.OrderId,
		PaymentType:            c.PaymentType,
		SignatureKey:           c.SignatureKey,
		StatusCode:             c.StatusCode,
		TransactionId:          c.TransactionId,
		TransactionStatus:      c.TransactionStatus,
		FraudStatus:            c.FraudStatus,
		SettlementTime:         c.SettlementTime,
		StatusMessage:          c.StatusMessage,
		MerchantId:             c.MerchantId,
		CardType:               c.CardType,
		ThreeDsVersion:         c.ThreeDsVersion,
		ChallengeCompletion:    c.ChallengeCompletion,
	}
}
