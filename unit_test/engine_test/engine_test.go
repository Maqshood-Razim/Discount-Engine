package engine_test

import (
	"path/filepath"
	"sync"
	"testing"

	"discount-engine/engine"
	"os"
)

// helper to write a temp file in t.TempDir
func writeTempFileInDir(t *testing.T, dir, name, content string) string {
	t.Helper()
	fp := filepath.Join(dir, name)
	if err := os.WriteFile(fp, []byte(content), 0644); err != nil {
		t.Fatalf("write temp file %s: %v", fp, err)
	}
	return fp
}

func TestEvaluate_NoDiscount(t *testing.T) {
	e := engine.NewEngine()

	tmp := `[{"rule_id":"r_high","description":"requires 1000","conditions":{"min_order_value":1000},"discount_percentage":50,"priority":1}]`
	dir := t.TempDir()
	tf := writeTempFileInDir(t, dir, "tmp_rules_no_discount.json", tmp)

	if err := e.LoadRulesFromFile(tf); err != nil {
		t.Fatalf("LoadRulesFromFile error: %v", err)
	}

	order := engine.Order{
		OrderTotal:   100,
		CustomerType: "regular",
	}
	chosen, matched, err := e.Evaluate(order)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if len(matched) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matched))
	}
	if chosen != nil {
		t.Fatalf("expected no chosen rule, got %v", chosen)
	}
}

func TestEvaluate_ConflictingRules(t *testing.T) {
	e := engine.NewEngine()
	tmp := `[
  {"rule_id":"rule_1","description":"10% off for orders over $100","conditions":{"min_order_value":100},"discount_percentage":10,"priority":1},
  {"rule_id":"rule_2","description":"15% off for premium customers","conditions":{"customer_type":"premium"},"discount_percentage":15,"priority":2},
  {"rule_id":"rule_3","description":"20 off for orders over 200","conditions":{"min_order_value":200},"discount_fixed":20,"priority":3}
]`
	dir := t.TempDir()
	tf := writeTempFileInDir(t, dir, "tmp_rules_conflict.json", tmp)

	if err := e.LoadRulesFromFile(tf); err != nil {
		t.Fatalf("LoadRulesFromFile error: %v", err)
	}

	order := engine.Order{OrderTotal: 250, CustomerType: "premium"}
	chosen, matched, err := e.Evaluate(order)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}

	if len(matched) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(matched))
	}
	if chosen == nil {
		t.Fatalf("expected chosen rule, got nil")
	}

	if chosen.Rule.RuleID != "rule_3" {
		t.Fatalf("expected rule_3 chosen due to highest priority, got %s", chosen.Rule.RuleID)
	}

	var found1, found2, found3 bool
	for _, m := range matched {
		switch m.Rule.RuleID {
		case "rule_1":
			found1 = true

			if got := m.Discount; got != 25 {
				t.Fatalf("rule_1 discount expected 25, got %v", got)
			}
		case "rule_2":
			found2 = true

			if got := m.Discount; got != 37.5 {
				t.Fatalf("rule_2 discount expected 37.5, got %v", got)
			}
		case "rule_3":
			found3 = true

			if got := m.Discount; got != 20 {
				t.Fatalf("rule_3 discount expected 20, got %v", got)
			}
		}
	}
	if !(found1 && found2 && found3) {
		t.Fatalf("did not find all expected matched rules")
	}
}

func TestEvaluate_EqualPriority_TieBreakAndDeterminism(t *testing.T) {
	t.Run("choose-larger-monetary-discount", func(t *testing.T) {
		e := engine.NewEngine()
		tmp := `[
  {"rule_id":"a","description":"10% off >100","conditions":{"min_order_value":100},"discount_percentage":10,"priority":5},
  {"rule_id":"b","description":"$30 off >100","conditions":{"min_order_value":100},"discount_fixed":30,"priority":5}
]`
		dir := t.TempDir()
		tf := writeTempFileInDir(t, dir, "tmp_rules_tie.json", tmp)

		if err := e.LoadRulesFromFile(tf); err != nil {
			t.Fatalf("LoadRulesFromFile error: %v", err)
		}

		order := engine.Order{OrderTotal: 400, CustomerType: "regular"}
		chosen, matched, err := e.Evaluate(order)
		if err != nil {
			t.Fatalf("Evaluate error: %v", err)
		}
		if len(matched) != 2 {
			t.Fatalf("expected 2 matches, got %d", len(matched))
		}
		if chosen == nil {
			t.Fatalf("expected chosen rule")
		}
		if chosen.Rule.RuleID != "a" {
			t.Fatalf("expected 'a' chosen for larger monetary discount but got %s", chosen.Rule.RuleID)
		}
	})

	t.Run("same-monetary-discount-tie-by-ruleid", func(t *testing.T) {

		e := engine.NewEngine()
		tmp := `[
  {"rule_id":"alpha","description":"$50 off","conditions":{"min_order_value":100},"discount_fixed":50,"priority":10},
  {"rule_id":"beta","description":"$50 off","conditions":{"min_order_value":100},"discount_fixed":50,"priority":10}
]`
		dir := t.TempDir()
		tf := writeTempFileInDir(t, dir, "tmp_rules_same_discount.json", tmp)

		if err := e.LoadRulesFromFile(tf); err != nil {
			t.Fatalf("LoadRulesFromFile error: %v", err)
		}

		order := engine.Order{OrderTotal: 200, CustomerType: "regular"}
		chosen, matched, err := e.Evaluate(order)
		if err != nil {
			t.Fatalf("Evaluate error: %v", err)
		}
		if len(matched) != 2 {
			t.Fatalf("expected 2 matches, got %d", len(matched))
		}
		if chosen == nil {
			t.Fatalf("expected chosen rule")
		}

		if chosen.Rule.RuleID != "alpha" {
			t.Fatalf("expected 'alpha' chosen by tie-break, got %s", chosen.Rule.RuleID)
		}
	})
}

func TestConcurrencySafety(t *testing.T) {
	e := engine.NewEngine()
	tmp := `[
  {"rule_id":"r1","description":"10% for >0","conditions":{"min_order_value":0},"discount_percentage":10,"priority":1}
]`
	dir := t.TempDir()
	tf := writeTempFileInDir(t, dir, "tmp_rules_concurrency.json", tmp)

	if err := e.LoadRulesFromFile(tf); err != nil {
		t.Fatalf("LoadRulesFromFile error: %v", err)
	}

	var wg sync.WaitGroup
	workers := 200
	wg.Add(workers)
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ { // call Evaluate multiple times per goroutine
				_, _, err := e.Evaluate(engine.Order{OrderTotal: 100, CustomerType: "regular"})
				if err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		t.Fatalf("concurrent evaluate error: %v", e)
	}
}
