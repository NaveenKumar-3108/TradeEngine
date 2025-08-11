package processor

import (
	"TradeEngine/db"
	"TradeEngine/models"
	"log"
	"strings"
	"time"
)

func CheckCurrPairs(pOrderReq models.OrderRequest) (bool, error) {
	log.Println("CheckCurrPairs(+)")

	lParts := strings.Split(pOrderReq.Pair, "/")

	var lFlag bool

	lBase := lParts[0]
	lQuote := lParts[1]

	lQuery := `SELECT COUNT(1) FROM currency_pairs WHERE base_currency = $1 AND quote_currency = $2`
	var lCount int
	lErr := db.GDBConnection.QueryRow(lQuery, lBase, lQuote).Scan(&lCount)
	if lErr != nil {
		log.Println("Erro:PCC01", lErr)
		return lFlag, lErr
	}
	if lCount != 0 {
		lFlag = true
	}
	log.Println("CheckCurrPairs(-)")
	return lFlag, nil
}

func InsertOrder(pOrderReq models.OrderRequest) (models.Order, error) {
	log.Println("InsertOrder(+)")
	var lOrder models.Order
	lQuery := `
		INSERT INTO orders (user_id, pair, side, price, quantity, filled_quantity, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 0, 'open', now())
		RETURNING id
	`

	var lOrderID int64
	lErr := db.GDBConnection.QueryRow(lQuery, pOrderReq.UserID, pOrderReq.Pair, pOrderReq.Side, pOrderReq.Price, pOrderReq.Quantity).Scan(&lOrderID)
	if lErr != nil {
		log.Println("Erro:PIO01", lErr)
		return lOrder, lErr
	} else {

		lOrder = models.Order{
			ID:        lOrderID,
			Pair:      pOrderReq.Pair,
			UserID:    pOrderReq.UserID,
			Side:      pOrderReq.Side,
			Price:     pOrderReq.Price,
			Quantity:  pOrderReq.Quantity,
			Status:    "open",
			CreatedAt: time.Now(),
		}
		if pOrderReq.Side == "buy" {
			BuyOrdersMap[pOrderReq.Pair] = append(BuyOrdersMap[pOrderReq.Pair], &lOrder)
		} else {
			SellOrdersMap[pOrderReq.Pair] = append(SellOrdersMap[pOrderReq.Pair], &lOrder)
		}

	}
	log.Println("InsertOrder(-)")
	return lOrder, nil

}

func UpdateOrderInDB(pOrder *models.Order) error {
	lQuery := `UPDATE orders SET filled_quantity=$1, status=$2 WHERE id=$3`
	_, lErr := db.GDBConnection.Exec(lQuery, pOrder.FilledQuantity, pOrder.Status, pOrder.ID)
	if lErr != nil {
		log.Println("Erro:PIU01", lErr)
		return lErr
	}
	return nil
}
