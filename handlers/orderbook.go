package handlers

import (
	"TradeEngine/common"
	"TradeEngine/models"
	"TradeEngine/processor"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func GetOrderDepth(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, credentials")

	log.Println("GetOrderDepth(+)")
	if !strings.EqualFold("GET", r.Method) {
		http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	var (
		lPair     string
		lDepthStr string
	)

	var lResp models.DepthResp
	lResp.Status = "success"

	lPair = r.URL.Query().Get("pair")
	lDepthStr = r.URL.Query().Get("depth")
	if lPair == "" || lDepthStr == "" {
		log.Println("Error:HGO01 missing  query param")
		lResp.Status = common.ERROR
		lResp.Msg = "missing  query param"
		goto Response
	} else {
		lDepth, lErr := strconv.Atoi(lDepthStr)
		if lErr != nil {
			log.Println("Error:HGO02", lErr)
			lResp.Status = common.ERROR
			lResp.Msg = lErr.Error()
			goto Response
		} else {
			lBuyLevels, lErr := processor.OrderBookLevels(lPair, "buy", lDepth)
			if lErr != nil {
				log.Println("Error :HGO03", lErr)
				lResp.Status = common.ERROR
				lResp.Msg = lErr.Error()
				goto Response
			} else {
				lSellLevels, lErr := processor.OrderBookLevels(lPair, "sell", lDepth)
				if lErr != nil {
					log.Println("Error :HGO03", lErr)
					lResp.Status = common.ERROR
					lResp.Msg = lErr.Error()
					goto Response
				} else {
					if len(lBuyLevels) == 0 && len(lSellLevels) == 0 {
						lResp.Status = common.ERROR
						lResp.Msg = "No depth Found"
						goto Response
					}
					lResp.Buy = lBuyLevels
					lResp.Sell = lSellLevels
					lResp.Msg = "Fetched Sucessfully"
				}
			}

		}
	}

Response:
	json.NewEncoder(w).Encode(lResp)
	log.Println("GetOrderDepth(-)")
}
