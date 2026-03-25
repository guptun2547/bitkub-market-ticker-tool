package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type TickerInfo struct {
	Symbol        string  `json:"symbol"`
	Last          float64 `json:"last,string"`
	QuoteVolume   float64 `json:"quote_volume,string"`
	High24Hr      float64 `json:"high_24_hr,string"`
	Low24Hr       float64 `json:"low_24_hr,string"`
	PercentChange float64 `json:"percent_change,string"`
}

func main() {

	// read old tickers from file and check file exist or not
	var firstRun bool
	var oldTickers []TickerInfo
	jsonOldtickers, err := os.ReadFile("tickers.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			firstRun = true
		} else {
			log.Fatalf("Error reading file: %v", err)
		}
	} else {
		// chnage old tickers to struct
		err = json.Unmarshal(jsonOldtickers, &oldTickers)
		if err != nil {
			log.Fatalf("Error parsing JSON: %v", err)
		}
	}

	// fetch new tickers from api
	resp, err := http.Get("https://api.bitkub.com/api/v3/market/ticker")
	if err != nil {
		log.Fatal("Error:", err)
	}
	defer resp.Body.Close()

	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading response body: ", err)
	}
	// fmt.Println(string(responseData))

	// parse json to struct
	var newTickers []TickerInfo
	err = json.Unmarshal(responseData, &newTickers)
	if err != nil {
		log.Fatal("Error parsing JSON: ", err)
	}

	fmt.Println("========== BITKUB MARKET TICKERS ==========")
	for _, ticker := range newTickers {
		fmt.Printf("----------------------\nSymbol: %s\nLast Price: %.2f\nQuote Volume: %.2f\nHigh 24hr: %.2f\nLow 24hr: %.2f\nPercent Change: %.2f%%\n",
			ticker.Symbol, ticker.Last, ticker.QuoteVolume, ticker.High24Hr, ticker.Low24Hr, ticker.PercentChange)
	}

	// compare old tickers with new tickerc
	if !firstRun {
		fmt.Printf("\n========== TABLE OF COINS WITH PRICE CHANGE ==========\n\n")
		hasChange := false
		var oldTickersMap = make(map[string]TickerInfo)
		for _, oldCoin := range oldTickers {
			oldTickersMap[oldCoin.Symbol] = oldCoin
		}

		for _, newCoin := range newTickers {
			oldCoin, exists := oldTickersMap[newCoin.Symbol]
			if exists {
				if oldCoin.Last != newCoin.Last {
					fmt.Printf("Symbol: %s price change from %.2f -> %.2f\n", oldCoin.Symbol, oldCoin.Last, newCoin.Last)
					hasChange = true
				}
			} else {
				fmt.Printf("----------------------\nSymbol: %s\nLast Price: %.2f\nQuote Volume: %.2f\nHigh 24hr: %.2f\nLow 24hr: %.2f\nPercent Change: %.2f%%\n", newCoin.Symbol, newCoin.Last, newCoin.QuoteVolume, newCoin.High24Hr, newCoin.Low24Hr, newCoin.PercentChange)
				hasChange = true
			}
		}
		if !hasChange {
			fmt.Println("No price change")
		}
	}

	// covert to json
	jsontickers, err := json.MarshalIndent(newTickers, "", "\t")
	if err != nil {
		log.Fatal("Error converting to JSON: ", err)
		return
	}
	// fmt.Print(string(jsontickers))
	err = os.WriteFile("tickers.json", jsontickers, 0644)
	if err != nil {
		log.Fatal("Error writing to file: ", err)
		return
	}

}
