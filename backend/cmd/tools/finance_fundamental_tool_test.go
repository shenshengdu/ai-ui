package tools

import (
	"strings"
	"testing"
)

func TestFinanceFundamentalRegistered(t *testing.T) {
	if !isFinanceTool("finance_fundamental") {
		t.Fatal("finance_fundamental must be a finance tool")
	}
	found := false
	for _, tl := range GetBuiltInTools() {
		if tl.Name == "finance_fundamental" {
			found = true
			if !strings.Contains(tl.Description, "not_applicable") {
				t.Fatal("description should explain not_applicable dimensions")
			}
		}
	}
	if !found {
		t.Fatal("finance_fundamental missing from built-in tools")
	}
}
