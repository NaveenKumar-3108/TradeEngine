package handlers

import (
	"TradeEngine/common"
	"TradeEngine/models"
	"TradeEngine/processor"
	"TradeEngine/validators"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func PlaceOrder(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, credentials")
	log.Println("PlaceOrder(+)")
	if !strings.EqualFold("POST", r.Method) {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	var lOrderReq models.OrderRequest
	var lOrderResp models.OrderResponse
	if lErr := json.NewDecoder(r.Body).Decode(&lOrderReq); lErr != nil {
		log.Println("Error :HAP01", lErr)
		lOrderResp.Status = common.ERROR
		lOrderResp.Msg = lErr.Error()
		goto Response
	} else {
		lErr := validators.ValidateOrderRequest(lOrderReq)
		if lErr != nil {
			log.Println("Error :HAP02", lErr)
			lOrderResp.Status = common.ERROR
			lOrderResp.Msg = lErr.Error()
			goto Response
		} else {
			lFlag, lErr := processor.CheckCurrPairs(lOrderReq)
			if lErr != nil {
				log.Println("Error :HAP03", lErr)
				lOrderResp.Status = common.ERROR
				lOrderResp.Msg = lErr.Error()
				goto Response
			} else {
				if !lFlag {
					log.Println("Error :HAP03", "Unsupported currency pairs")
					lOrderResp.Status = common.ERROR
					lOrderResp.Msg = "Unsupported currency pairs"
					goto Response
				} else {
					lOrder, lErr := processor.InsertOrder(lOrderReq)
					if lErr != nil {
						log.Println("Error :HAP03", lErr)
						lOrderResp.Status = common.ERROR
						lOrderResp.Msg = lErr.Error()
						goto Response
					} else {
						lErr := processor.MatchOrder(&lOrder)
						if lErr != nil {
							log.Println("Error :HAP04", lErr)
							lOrderResp.Status = common.ERROR
							lOrderResp.Msg = lErr.Error()
							goto Response
						} else {
							lOrderResp.OrderDetails = lOrder
							lOrderResp.Status = common.SUCCESS
							lOrderResp.Msg = "Order Placed Successfully"
						}
					}

				}
			}

		}

	}
Response:
	json.NewEncoder(w).Encode(lOrderResp)
	log.Println("PlaceOrder(-)")
}
