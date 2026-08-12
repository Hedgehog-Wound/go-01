package report

import (
	"sort"
	"time"

	"github.com/Hedgehog-Wound/go-01/internal/model"
)

type Summary struct {
	From           time.Time
	To             time.Time
	Income         model.Money
	Expense        model.Money
	Net            model.Money
	CategoryTotals map[string]model.Money
	Upcoming       []ProjectedCharge
}

type ProjectedCharge struct {
	Date     time.Time
	Name     string
	Category string
	Amount   model.Money
}

func Build(transactions []model.Transaction, subscriptions []model.Subscription, from, to time.Time) Summary {
	summary := Summary{
		From:           from,
		To:             to,
		CategoryTotals: map[string]model.Money{},
	}

	for _, transaction := range transactions {
		if transaction.Date.Before(from) || transaction.Date.After(to) {
			continue
		}

		if transaction.Amount >= 0 {
			summary.Income += transaction.Amount
		} else {
			summary.Expense += transaction.Amount
		}
		summary.CategoryTotals[transaction.Category] += transaction.Amount
	}

	for _, subscription := range subscriptions {
		for _, charge := range ProjectSubscription(subscription, from, to) {
			summary.Upcoming = append(summary.Upcoming, charge)
			summary.Expense -= charge.Amount
			summary.CategoryTotals[charge.Category] -= charge.Amount
		}
	}

	summary.Net = summary.Income + summary.Expense
	sort.Slice(summary.Upcoming, func(i, j int) bool {
		if summary.Upcoming[i].Date.Equal(summary.Upcoming[j].Date) {
			return summary.Upcoming[i].Name < summary.Upcoming[j].Name
		}
		return summary.Upcoming[i].Date.Before(summary.Upcoming[j].Date)
	})

	return summary
}

func ProjectSubscription(subscription model.Subscription, from, to time.Time) []ProjectedCharge {
	charges := []ProjectedCharge{}
	next := subscription.StartedAt

	for next.Before(from) {
		next = next.AddDate(0, subscription.IntervalMonths, 0)
	}

	for !next.After(to) {
		charges = append(charges, ProjectedCharge{
			Date:     next,
			Name:     subscription.Name,
			Category: subscription.Category,
			Amount:   subscription.Amount,
		})
		next = next.AddDate(0, subscription.IntervalMonths, 0)
	}

	return charges
}
