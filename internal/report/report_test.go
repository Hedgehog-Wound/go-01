package report

import (
	"testing"
	"time"

	"github.com/Hedgehog-Wound/go-01/internal/model"
)

func TestBuildSummarizesTransactionsAndSubscriptions(t *testing.T) {
	from := mustDate(t, "2026-08-01")
	to := mustDate(t, "2026-09-30")

	transactions := []model.Transaction{
		{ID: "salary", Date: mustDate(t, "2026-08-05"), Description: "Salary", Category: "income", Amount: model.NewMoney(4200)},
		{ID: "rent", Date: mustDate(t, "2026-08-01"), Description: "Rent", Category: "housing", Amount: model.NewMoney(-1500)},
		{ID: "old", Date: mustDate(t, "2026-07-31"), Description: "Coffee", Category: "food", Amount: model.NewMoney(-4.5)},
	}
	subscriptions := []model.Subscription{
		{Name: "Music", Category: "entertainment", Amount: model.NewMoney(10.99), StartedAt: mustDate(t, "2026-08-15"), IntervalMonths: 1},
	}

	summary := Build(transactions, subscriptions, from, to)

	if got, want := summary.Income, model.NewMoney(4200); got != want {
		t.Fatalf("income = %v, want %v", got, want)
	}
	if got, want := summary.Expense, model.NewMoney(-1521.98); got != want {
		t.Fatalf("expense = %v, want %v", got, want)
	}
	if got, want := len(summary.Upcoming), 2; got != want {
		t.Fatalf("upcoming count = %d, want %d", got, want)
	}
}

func TestProjectSubscriptionHandlesRegularMonthlyDates(t *testing.T) {
	subscription := model.Subscription{
		Name:           "Gym",
		Category:       "health",
		Amount:         model.NewMoney(49),
		StartedAt:      mustDate(t, "2026-01-10"),
		IntervalMonths: 1,
	}

	charges := ProjectSubscription(subscription, mustDate(t, "2026-03-01"), mustDate(t, "2026-05-31"))

	if got, want := len(charges), 3; got != want {
		t.Fatalf("charge count = %d, want %d", got, want)
	}
	if got, want := charges[0].Date, mustDate(t, "2026-03-10"); !got.Equal(want) {
		t.Fatalf("first charge = %s, want %s", got, want)
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatalf("parse date %q: %v", value, err)
	}
	return parsed
}
