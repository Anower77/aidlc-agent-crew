package ai

import "encoding/json"

const (
	toolGoodsOnHand       = "goods_on_hand"
	toolGoodsReceived     = "goods_received"
	toolGoodsSold         = "goods_sold"
	toolOutOfStock        = "out_of_stock"
	toolRunningLow        = "running_low"
	toolRunOutInThreeDays = "run_out_in_three_days"
	toolTopSellers        = "top_sellers"
	toolUnitsLeft         = "units_left"
	toolReorder           = "reorder"
	toolFollowUp          = "follow_up"
	argProductName        = "product_name"
)

const noParams = `{"type":"object","properties":{},"additionalProperties":false}`

const unitsLeftParams = `{"type":"object","properties":{"product_name":{"type":"string"}},"required":["product_name"],"additionalProperties":false}`

type toolSpec struct {
	Type     string       `json:"type"`
	Function functionSpec `json:"function"`
}

type functionSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

func stockTools() []toolSpec {
	defs := []struct {
		name        string
		description string
		parameters  string
	}{
		{toolGoodsOnHand, "Goods on hand for every product in this shop", noParams},
		{toolGoodsReceived, "Each goods-received entry, oldest first", noParams},
		{toolGoodsSold, "Every sale in the shop, oldest first, plus the current 7-day UTC window", noParams},
		{toolOutOfStock, "Products with no units left", noParams},
		{toolRunningLow, "Products that still have units at or below the minimum", noParams},
		{toolRunOutInThreeDays, "Products estimated to run out in three days", noParams},
		{toolTopSellers, "At most five products by units sold in the 7-day UTC window", noParams},
		{toolUnitsLeft, "Units on hand for one named product", unitsLeftParams},
		{toolReorder, "What to reorder, in the architecture order", noParams},
		{toolFollowUp, "Units on hand for the products named in the previous answer", noParams},
	}
	out := make([]toolSpec, 0, len(defs))
	for _, def := range defs {
		out = append(out, toolSpec{
			Type: "function",
			Function: functionSpec{
				Name:        def.name,
				Description: def.description,
				Parameters:  json.RawMessage(def.parameters),
			},
		})
	}
	return out
}

func knownTool(name string) bool {
	for _, tool := range stockTools() {
		if tool.Function.Name == name {
			return true
		}
	}
	return false
}
