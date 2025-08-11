package processor

import (
	"TradeEngine/db"
	"TradeEngine/models"
	"log"
)

func UserOrders(pUserID int) ([]models.Order, error) {
	log.Println("UserOrders(+)")
	lQuery := `
		SELECT id, user_id, pair, side, price, quantity, filled_quantity, status, created_at
		FROM orders
		WHERE user_id = $1 AND status IN ('open','partial','filled')
		ORDER BY created_at DESC
	`

	lRows, lErr := db.GDBConnection.Query(lQuery, pUserID)
	if lErr != nil {
		log.Println("Error:PUO01", lErr)
		return nil, lErr
	}
	defer lRows.Close()

	var lOrders []models.Order
	for lRows.Next() {
		var lOrder models.Order
		lErr = lRows.Scan(&lOrder.ID, &lOrder.UserID, &lOrder.Pair, &lOrder.Side, &lOrder.Price, &lOrder.Quantity, &lOrder.FilledQuantity, &lOrder.Status, &lOrder.CreatedAt)
		if lErr != nil {
			log.Println("Error:PUO02", lErr)
			return nil, lErr
		}
		lOrders = append(lOrders, lOrder)
	}
	log.Println("UserOrders(-)")
	return lOrders, nil
}
