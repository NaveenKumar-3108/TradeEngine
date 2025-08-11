package processor

import (
	"TradeEngine/models"
	"errors"
	"log"
	"sort"
)

var BuyOrdersMap = make(map[string][]*models.Order)
var SellOrdersMap = make(map[string][]*models.Order)

func MatchOrder(pNewOrder *models.Order) error {
	log.Println("MatchOrder(+)")
	if pNewOrder.Side == "buy" {
		return MatchBuyOrder(pNewOrder)
	} else if pNewOrder.Side == "sell" {
		return MatchSellOrder(pNewOrder)
	}
	log.Println("MatchOrder(-)")
	return errors.New("invalid order side")
}

func MatchBuyOrder(pNewOrder *models.Order) error {
	log.Println("MatchBuyOrder(+)")
	lPair := pNewOrder.Pair
	lSellOrders := SellOrdersMap[lPair]

	sort.Slice(lSellOrders, func(i, j int) bool {
		if lSellOrders[i].Price == lSellOrders[j].Price {
			return lSellOrders[i].CreatedAt.Before(lSellOrders[j].CreatedAt)
		}
		return lSellOrders[i].Price < lSellOrders[j].Price
	})

	lRemainingQty := pNewOrder.Quantity - pNewOrder.FilledQuantity

	for i := 0; i < len(lSellOrders) && lRemainingQty > 0; i++ {
		lSell := lSellOrders[i]
		lSellRemaining := lSell.Quantity - lSell.FilledQuantity

		if pNewOrder.Price < lSell.Price {
			break
		}

		lMatchQty := lRemainingQty
		if lSellRemaining < lMatchQty {
			lMatchQty = lSellRemaining
		}

		pNewOrder.FilledQuantity += lMatchQty
		lSell.FilledQuantity += lMatchQty
		lRemainingQty -= lMatchQty

		if pNewOrder.FilledQuantity == pNewOrder.Quantity {
			pNewOrder.Status = "filled"
		} else {
			pNewOrder.Status = "partial"
		}

		if lSell.FilledQuantity == lSell.Quantity {
			lSell.Status = "filled"
		} else {
			lSell.Status = "partial"
		}

		lErr := UpdateOrderInDB(lSell)
		if lErr != nil {
			log.Println("Error:PMB01", lErr)
			return lErr
		}

		if lSell.Status == "filled" {
			lSellOrders = append(lSellOrders[:i], lSellOrders[i+1:]...)
			i--
		}
	}

	lErr := UpdateOrderInDB(pNewOrder)
	if lErr != nil {
		log.Println("Error:PMB02", lErr)
		return lErr
	}

	SellOrdersMap[lPair] = lSellOrders
	BuyOrdersMap[lPair] = append(BuyOrdersMap[lPair], pNewOrder)

	log.Println("MatchBuyOrder(-)")
	return nil
}

func MatchSellOrder(pNewOrder *models.Order) error {
	log.Println("MatchSellOrder(+)")
	lPair := pNewOrder.Pair
	lBuyOrders := BuyOrdersMap[lPair]

	sort.Slice(lBuyOrders, func(i, j int) bool {
		if lBuyOrders[i].Price == lBuyOrders[j].Price {
			return lBuyOrders[i].CreatedAt.Before(lBuyOrders[j].CreatedAt)
		}
		return lBuyOrders[i].Price > lBuyOrders[j].Price
	})

	lRemainingQty := pNewOrder.Quantity - pNewOrder.FilledQuantity

	for i := 0; i < len(lBuyOrders) && lRemainingQty > 0; i++ {
		lBuy := lBuyOrders[i]
		lBuyRemaining := lBuy.Quantity - lBuy.FilledQuantity

		if pNewOrder.Price > lBuy.Price {
			break
		}

		lMatchQty := lRemainingQty
		if lBuyRemaining < lMatchQty {
			lMatchQty = lBuyRemaining
		}

		pNewOrder.FilledQuantity += lMatchQty
		lBuy.FilledQuantity += lMatchQty
		lRemainingQty -= lMatchQty

		if pNewOrder.FilledQuantity == pNewOrder.Quantity {
			pNewOrder.Status = "filled"
		} else {
			pNewOrder.Status = "partial"
		}

		if lBuy.FilledQuantity == lBuy.Quantity {
			lBuy.Status = "filled"
		} else {
			lBuy.Status = "partial"
		}

		lErr := UpdateOrderInDB(lBuy)
		if lErr != nil {
			log.Println("Error:PMS01", lErr)
			return lErr
		}

		if lBuy.Status == "filled" {
			lBuyOrders = append(lBuyOrders[:i], lBuyOrders[i+1:]...)
			i--
		}
	}

	lErr := UpdateOrderInDB(pNewOrder)
	if lErr != nil {
		log.Println("Error:PMS02", lErr)
		return lErr
	}

	BuyOrdersMap[lPair] = lBuyOrders
	SellOrdersMap[lPair] = append(SellOrdersMap[lPair], pNewOrder)

	log.Println("MatchSellOrder(-)")
	return nil

}
