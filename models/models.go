package models

type Rule struct {
	ID                 uint     `json:"id"`
	RuleID             string   `json:"rule_id"`
	Description        string   `json:"description"`
	MinOrderValue      *float64 `json:"min_order_value"`
	CustomerType       *string  `json:"customer_type"`
	DiscountPercentage *float64 `json:"discount_percentage"`
	DiscountFixed      *float64 `json:"discount_fixed"`
	Priority           int      `json:"priority"`
}

type AppliedDiscount struct {
	ID           uint    `json:"id"`
	OrderTotal   float64 `json:"order_total"`
	CustomerType string  `json:"customer_type"`
	RuleID       string  `json:"rule_id"`
	Discount     float64 `json:"discount"`
	FinalTotal   float64 `json:"final_total"`
}
