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

func GetUserOrders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, credentials")
	log.Println("GetUserOrders(+)")
	if !strings.EqualFold("GET", r.Method) {
		http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	var lResp models.UserOrdersResponse
	lResp.Status = "success"

	lUserStr := r.URL.Query().Get("user_id")
	if lUserStr == "" {
		log.Println("Error:HGU01 missing  query param")
		lResp.Status = common.ERROR
		lResp.Msg = "missing  query param"
		goto Response
	} else {
		lUser, lErr := strconv.Atoi(lUserStr)
		if lErr != nil {
			log.Println("Error:HGU02", lErr)
			lResp.Status = common.ERROR
			lResp.Msg = lErr.Error()
			goto Response
		} else {
			lUserOrders, lErr := processor.UserOrders(lUser)
			if lErr != nil {
				log.Println("Error :HGU03", lErr)
				lResp.Status = common.ERROR
				lResp.Msg = lErr.Error()
				goto Response
			} else {
				if len(lUserOrders) == 0 {
					lResp.Status = common.ERROR
					lResp.Msg = "No records Found"
					goto Response
				}
				lResp.Orders = lUserOrders
				lResp.Msg = "Fetched Sucessfully"

			}

		}
	}

Response:
	json.NewEncoder(w).Encode(lResp)
	log.Println("GetUserOrders(-)")
}
