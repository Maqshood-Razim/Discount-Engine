package handlers

import (
	"discount-engine/engine"
	"encoding/json"
	"log"
	"net/http"
)

type ApplyRequest struct {
	OrderTotal   float64 `json:"order_total"`
	CustomerType string  `json:"customer_type"`
}

type ApplyResponse struct {
	AppliedRule    *string                  `json:"applied_rule,omitempty"`
	DiscountAmount float64                  `json:"discount_amount"`
	FinalTotal     float64                  `json:"final_total"`
	MatchedRules   []map[string]interface{} `json:"matched_rules"`
	Message        string                   `json:"message,omitempty"`
}

func NewApplyHandler(e *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ApplyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request payload", http.StatusBadRequest)
			return
		}

		order := engine.Order{
			OrderTotal:   req.OrderTotal,
			CustomerType: req.CustomerType,
		}

		chosen, matched, err := e.Evaluate(order)
		if err != nil {
			http.Error(w, "evaluation error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		resp := ApplyResponse{
			DiscountAmount: 0,
			FinalTotal:     req.OrderTotal,
			MatchedRules:   []map[string]interface{}{},
		}

		for _, m := range matched {
			resp.MatchedRules = append(resp.MatchedRules, map[string]interface{}{
				"rule_id":     m.Rule.RuleID,
				"description": m.Rule.Description,
				"priority":    m.Rule.Priority,
				"discount":    m.Discount,
				"final_total": m.FinalTotal,
			})
		}

		if chosen != nil {
			resp.AppliedRule = &chosen.Rule.RuleID
			resp.DiscountAmount = chosen.Discount
			resp.FinalTotal = chosen.FinalTotal
			resp.Message = "discount applied"
		
			if err := e.SaveAppliedDiscount(order, chosen); err != nil {
				log.Printf("failed to persist applied discount: %v", err)
			}
		} else {
			resp.Message = "no discount applicable"
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
