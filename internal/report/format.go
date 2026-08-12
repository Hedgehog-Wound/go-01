package report

import (
	"fmt"
	"sort"
	"strings"
)

const dateLayout = "2006-01-02"

func Format(summary Summary) string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "Cashtrail report\n")
	fmt.Fprintf(&builder, "Period: %s to %s\n\n", summary.From.Format(dateLayout), summary.To.Format(dateLayout))
	fmt.Fprintf(&builder, "Income:  %10.2f\n", summary.Income.Float64())
	fmt.Fprintf(&builder, "Expense: %10.2f\n", summary.Expense.Float64())
	fmt.Fprintf(&builder, "Net:     %10.2f\n\n", summary.Net.Float64())

	fmt.Fprintf(&builder, "Category totals\n")
	categories := make([]string, 0, len(summary.CategoryTotals))
	for category := range summary.CategoryTotals {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	for _, category := range categories {
		fmt.Fprintf(&builder, "  %-18s %10.2f\n", category, summary.CategoryTotals[category].Float64())
	}

	fmt.Fprintf(&builder, "\nUpcoming subscriptions\n")
	if len(summary.Upcoming) == 0 {
		fmt.Fprintf(&builder, "  none\n")
		return builder.String()
	}

	for _, charge := range summary.Upcoming {
		fmt.Fprintf(&builder, "  %s  %-18s %10.2f\n", charge.Date.Format(dateLayout), charge.Name, charge.Amount.Float64())
	}

	return builder.String()
}
