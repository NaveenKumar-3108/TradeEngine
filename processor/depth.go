package processor

import (
	"TradeEngine/db"
	"TradeEngine/models"
	"fmt"
	"log"
)

func OrderBookLevels(pPair string, pSide string, pLimit int) ([]models.Depth, error) {
	log.Println("OrderBookLevels(+)")
	lOrder := "ASC"
	if pSide == "buy" {
		lOrder = "DESC"
	}

	lQuery := fmt.Sprintf(`
		SELECT price, SUM(quantity - filled_quantity) AS quantity
		FROM orders
		WHERE pair = $1 AND side = $2 AND status IN ('open', 'partial')
		GROUP BY price
		ORDER BY price %s
		LIMIT $3
	`, lOrder)

	lRows, lErr := db.GDBConnection.Query(lQuery, pPair, pSide, pLimit)
	if lErr != nil {
		return nil, lErr
	}
	defer lRows.Close()

	var lLevels []models.Depth
	for lRows.Next() {
		var lLvl models.Depth
		lErr := lRows.Scan(&lLvl.Price, &lLvl.Quantity)
		if lErr != nil {
			return nil, lErr
		}
		lLevels = append(lLevels, lLvl)
	}
	log.Println("OrderBookLevels(-)")
	return lLevels, nil
}
