package processor

import (
	"TradeEngine/db"
	"TradeEngine/models"
	"errors"
	"log"
)

func InsertCurrPairs(pCurrPairs models.CurrPairs) error {
	log.Println("InsertCurrPairs(+)")

	lQuery := `
		INSERT INTO currency_pairs (base_currency, quote_currency)
		VALUES ($1, $2)
		ON CONFLICT (base_currency, quote_currency) DO NOTHING;
	`

	lResult, lErr := db.GDBConnection.Exec(lQuery, pCurrPairs.Base, pCurrPairs.Quote)
	if lErr != nil {
		log.Println("Error :PIC01", lErr)
		return lErr
	}

	lRows, _ := lResult.RowsAffected()
	if lRows == 0 {
		log.Println("Error :PIC02", "Pairs are already found")
		return errors.New("Pairs are already found")
	}

	log.Println("InsertCurrPairs(-)")
	return nil
}
