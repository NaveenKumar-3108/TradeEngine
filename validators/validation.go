package validators

import (
	"TradeEngine/models"
	"errors"
	"log"
	"strings"
)

func CurrencyValidation(pCurrPairs models.CurrPairs) (bool, string) {
	log.Println("CurrencyValidation(+)")
	if pCurrPairs.Base == "" || pCurrPairs.Quote == "" {
		return false, "Reqired data is missing"
	}

	log.Println("CurrencyValidation(+-)")
	return true, ""
}

func ValidateOrderRequest(pReq models.OrderRequest) error {
	if strings.TrimSpace(pReq.Pair) == "" {
		return errors.New("pair is required")
	}

	if pReq.Side != "buy" && pReq.Side != "sell" {
		return errors.New("side must be 'buy' or 'sell'")
	}

	if pReq.Price <= 0 {
		return errors.New("price must be greater than zero")
	}

	if pReq.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	if pReq.UserID <= 0 {
		return errors.New("user_id is required and must be positive")
	}

	return nil
}
