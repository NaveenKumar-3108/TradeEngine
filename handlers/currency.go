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

func AddCurrPairs(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, credentials")
	log.Println("AddCurrPairs(+)")
	if !strings.EqualFold("POST", r.Method) {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	var lCurrPairsReq models.CurrPairs
	var lCurrPairsResp models.CurrPairsResp
	lCurrPairsResp.Status = common.SUCCESS
	if lErr := json.NewDecoder(r.Body).Decode(&lCurrPairsReq); lErr != nil {
		log.Println("Error :HAC01", lErr)
		lCurrPairsResp.Status = common.ERROR
		lCurrPairsResp.Msg = lErr.Error()
		goto Response
	} else {
		lValid, lMsg := validators.CurrencyValidation(lCurrPairsReq)
		if !lValid {
			log.Println("Error :HAC02", lMsg)
			lCurrPairsResp.Status = common.ERROR
			lCurrPairsResp.Msg = lMsg
			goto Response
		} else {
			lErr := processor.InsertCurrPairs(lCurrPairsReq)
			if lErr != nil {
				log.Println("Error :HAC03", lMsg)
				lCurrPairsResp.Status = common.ERROR
				lCurrPairsResp.Msg = lErr.Error()
				goto Response
			} else {
				lCurrPairsResp.Msg = "Uploaded Successfully"
			}
		}
	}

Response:
	json.NewEncoder(w).Encode(lCurrPairsResp)
	log.Println("AddCurrPairs(-)")
}
