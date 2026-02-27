package processor

type ReceiptItem struct {
	Name         string  `json:"name"`
	Quantity     int     `json:"quantity"`
	Price        float64 `json:"price"`
	PricePerItem float64 `json:"pricePerItem"`
	Savings      float64 `json:"savings"`
}

type ReceiptData struct {
	ShopName           string        `json:"shopName"`
	StoreLocation      string        `json:"storeLocation"`
	Date               string        `json:"date"`
	Time               string        `json:"time"`
	TotalPayed         float64       `json:"totalPayed"`
	TotalSavings       float64       `json:"totalSavings"`
	Items              []ReceiptItem `json:"items"`
	TotalNumberOfItems int           `json:"totalNumberOfItems"`
}
