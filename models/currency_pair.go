package models

type CurrPairs struct {
	Base  string `json:"base"`
	Quote string `json:"quote"`
}

type CurrPairsResp struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
}
