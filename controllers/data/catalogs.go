package mydata

type CatalogResponse struct {
	Data     []Catalogs  `json:"data"`
	Accounts interface{} `json:"accounts"`
	Page     int         `json:"page"`
	Total    int         `json:"total"`
	Rows     int         `json:"rows"`
}

type Catalogs struct {
	AccountId   int    `json:"account_id"`
	Account     string `json:"account"`
	ImagePath   string `json:"image_path"`
	ProductId   int    `json:"product_id"` // to fix
	Sku         string `json:"sku"`
	Barcode     string `json:"barcode"`
	Description string `json:"description"`
	TotalOnHand int    `json:"total_on_hand"`
	Available   int    `json:"available"`
	Asign       int    `json:"asign"`
	Reserved    int    `json:"reserved"`
	Blocked     int    `json:"blocked"`
	Hurt        int    `json:"hurt"`
	CrossDock   int    `json:"cross_dock"`
	InTransit   int    `json:"in_transit"`
	BackOrder   int    `json:"back_order"`
}
