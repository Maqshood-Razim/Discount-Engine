package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"

	"discount-engine/config"
	"discount-engine/models"
)
type Order struct {
	OrderTotal   float64 `json:"order_total"`
	CustomerType string  `json:"customer_type"`
}

type MatchResult struct {
	Rule         models.Rule `json:"rule"`
	Discount     float64     `json:"discount"`
	FinalTotal   float64     `json:"final_total"`
	ConditionMet bool        `json:"-"`
}

type Engine struct {
	mu    sync.RWMutex
	rules []models.Rule
}

func NewEngine() *Engine {
	e := &Engine{}
	
	if config.DB != nil {
		_ = e.LoadRulesFromDB()
	}
	return e
}

func (e *Engine) LoadRulesFromFile(fp string) error {
	b, err := os.ReadFile(fp)
	if err != nil {
		return err
	}

	// Structure matching the JSON format
	type rawRule struct {
		RuleID             string                 `json:"rule_id"`
		Description        string                 `json:"description"`
		Conditions         map[string]interface{} `json:"conditions"`
		DiscountPercentage *float64               `json:"discount_percentage"`
		DiscountFixed      *float64               `json:"discount_fixed"`
		Priority           int                    `json:"priority"`
	}

	var raw []rawRule
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}

	var parsed []models.Rule
	for _, r := range raw {
		var minOrder *float64
		var custType *string

		if v, ok := r.Conditions["min_order_value"]; ok {
			switch vv := v.(type) {
			case float64:
				minOrder = new(float64)
				*minOrder = vv
			case int:
				tmp := float64(vv)
				minOrder = &tmp
			}
		}
		if v, ok := r.Conditions["customer_type"]; ok {
			if s, ok := v.(string); ok {
				custType = &s
			}
		}

		parsed = append(parsed, models.Rule{
			RuleID:             r.RuleID,
			Description:        r.Description,
			MinOrderValue:      minOrder,
			CustomerType:       custType,
			DiscountPercentage: r.DiscountPercentage,
			DiscountFixed:      r.DiscountFixed,
			Priority:           r.Priority,
		})
	}


	if config.DB != nil {
		for _, pr := range parsed {
		
			var existing models.Rule
			tx := config.DB.Where("rule_id = ?", pr.RuleID).First(&existing)
			if tx.Error != nil && tx.Error.Error() != "record not found" && tx.RowsAffected == 0 {
				
			}
			pr.ID = existing.ID
			config.DB.Save(&pr)
		}
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules = parsed
	return nil
}

func (e *Engine) LoadRulesFromDB() error {
	if config.DB == nil {
		return errors.New("db is nil")
	}
	var rules []models.Rule
	if err := config.DB.Find(&rules).Error; err != nil {
		return err
	}
	e.mu.Lock()
	e.rules = rules
	e.mu.Unlock()
	return nil
}

func (e *Engine) GetRules() []models.Rule {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]models.Rule, len(e.rules))
	copy(out, e.rules)
	return out
}

func (e *Engine) Evaluate(order Order) (chosen *MatchResult, matched []MatchResult, err error) {
	rules := e.GetRules()
	if len(rules) == 0 {
		return nil, nil, errors.New("no rules loaded")
	}

	for _, r := range rules {
		ok := true
		
		if r.MinOrderValue != nil {
			if order.OrderTotal < *r.MinOrderValue {
				ok = false
			}
		}

		if r.CustomerType != nil {
			if order.CustomerType != *r.CustomerType {
				ok = false
			}
		}

		if ok {
			discount := computeDiscountAmount(order.OrderTotal, r)
			final := order.OrderTotal - discount
			if final < 0 {
				final = 0
			}
			matched = append(matched, MatchResult{
				Rule:         r,
				Discount:     discount,
				FinalTotal:   final,
				ConditionMet: true,
			})
		}
	}

	if len(matched) == 0 {
		return nil, matched, nil
	}

	highestPriority := matched[0].Rule.Priority
	for _, m := range matched {
		if m.Rule.Priority > highestPriority {
			highestPriority = m.Rule.Priority
		}
	}


	var top []MatchResult
	for _, m := range matched {
		if m.Rule.Priority == highestPriority {
			top = append(top, m)
		}
	}


	sort.Slice(top, func(i, j int) bool {
		
		if top[i].Discount == top[j].Discount {
			return top[i].Rule.RuleID < top[j].Rule.RuleID
		}
		return top[i].Discount > top[j].Discount
	})


	chosen = &top[0]
	return chosen, matched, nil
}

func computeDiscountAmount(orderTotal float64, r models.Rule) float64 {
	if r.DiscountPercentage != nil {
		return (orderTotal * (*r.DiscountPercentage)) / 100.0
	}
	if r.DiscountFixed != nil {
		return *r.DiscountFixed
	}
	return 0
}

func RuleIDsFromMatches(matches []MatchResult) []string {
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.Rule.RuleID)
	}
	return out
}

func (e *Engine) SaveAppliedDiscount(order Order, chosen *MatchResult) error {
	if chosen == nil {
		return nil
	}
	if config.DB == nil {
		return nil
	}
	rec := models.AppliedDiscount{
		OrderTotal:   order.OrderTotal,
		CustomerType: order.CustomerType,
		RuleID:       chosen.Rule.RuleID,
		Discount:     chosen.Discount,
		FinalTotal:   chosen.FinalTotal,
	}
	return config.DB.Create(&rec).Error
}

func (e *Engine) LoadAndPersistFromFile(fp string) error {
	return e.LoadRulesFromFile(fp)
}


func (e *Engine) PrintRules() {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, r := range e.rules {
		fmt.Printf("Rule: %s, Priority: %d, MinOrder: %v, CustType: %v, Pct: %v, Fixed: %v\n",
			r.RuleID, r.Priority, r.MinOrderValue, r.CustomerType, r.DiscountPercentage, r.DiscountFixed)
	}
}
