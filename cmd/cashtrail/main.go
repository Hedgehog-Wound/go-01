package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Hedgehog-Wound/go-01/internal/report"
	"github.com/Hedgehog-Wound/go-01/internal/store"
)

const dateLayout = "2006-01-02"

func main() {
	transactionsPath := flag.String("transactions", "", "path to a JSON transactions file")
	subscriptionsPath := flag.String("subscriptions", "", "path to a JSON subscriptions file")
	fromValue := flag.String("from", "", "start date, formatted as YYYY-MM-DD")
	toValue := flag.String("to", "", "end date, formatted as YYYY-MM-DD")
	flag.Parse()

	if *transactionsPath == "" || *subscriptionsPath == "" || *fromValue == "" || *toValue == "" {
		fmt.Fprintln(os.Stderr, "usage: cashtrail -transactions FILE -subscriptions FILE -from YYYY-MM-DD -to YYYY-MM-DD")
		os.Exit(2)
	}

	from, err := time.Parse(dateLayout, *fromValue)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid -from date: %v\n", err)
		os.Exit(2)
	}

	to, err := time.Parse(dateLayout, *toValue)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid -to date: %v\n", err)
		os.Exit(2)
	}

	transactions, err := store.LoadTransactions(*transactionsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load transactions: %v\n", err)
		os.Exit(1)
	}

	subscriptions, err := store.LoadSubscriptions(*subscriptionsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load subscriptions: %v\n", err)
		os.Exit(1)
	}

	summary := report.Build(transactions, subscriptions, from, to)
	fmt.Print(report.Format(summary))
}
