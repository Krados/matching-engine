package main

import (
	"bufio"
	"flag"
	"log"
	"os"
	"strconv"
	"strings"

	engine "github.com/Krados/matching-engine"
)

var testFileName = flag.String("file", "", "input file name")

func main() {
	flag.Parse()
	f, err := os.Open(*testFileName)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	e := engine.NewMatchingEngine("NVDA", 0.05)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		parts := strings.Split(line, ";")
		if len(parts) != 7 {
			log.Printf("invalid line: %s", line)
			continue
		}

		parse := func(s string) uint64 {
			v, e := strconv.ParseUint(s, 10, 64)
			if e != nil {
				log.Fatalf("parse error %q: %v", s, e)
			}
			return v
		}

		orderID := parse(parts[0])
		side := engine.Side(parse(parts[1]))
		orderStrategy := engine.OrderStrategy(parse(parts[2]))
		orderType := engine.OrderType(parse(parts[3]))
		ownerID := parse(parts[4])
		price := parse(parts[5])
		quantity := parse(parts[6])

		// For market orders, override price with the appropriate sentinel
		if orderType == engine.Market {
			if side == engine.Bid {
				price = engine.BidMarketPrice
			} else {
				price = engine.AskMarketPrice
			}
		}

		req := &engine.MatchingRequest{
			Side:          side,
			OrderStrategy: orderStrategy,
			OrderType:     orderType,
			OwnerID:       ownerID,
			OrderID:       orderID,
			Price:         price,
			Quantity:      quantity,
		}

		e.ProcessOrder(req)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
