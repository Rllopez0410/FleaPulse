package main

import (
	"bufio"
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

//add a filter command to filter out item types

func cleanInput(text string) []string {
	wordArr := strings.Fields(strings.ToLower(text))
	return wordArr
}

func commandKill(_db *sql.DB) error {
	fmt.Println("Closing the FleaScanner... Goodluck!")
	os.Exit(0)
	return nil
}

func commandMan(_db *sql.DB) error {
	return nil
}

func commandConfig(_db *sql.DB) error {
	fmt.Println("Configurations:")
	fmt.Printf("	[1]<->Mode: %s\n", newConfig.mode)
	fmt.Printf("	[2]<->Rate: %v\n", newConfig.rate)
	fmt.Printf("	[3]<->Price history limit: %v\n", newConfig.price_history_limit)
	fmt.Printf("	[4]<->Profit margin: %v\n", newConfig.profitMargin)
	fmt.Printf("	[5]<->Price history retention: %d\n", newConfig.retainRate)
	fmt.Printf("	[0]<->Exit\n")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("Select a configuration to change: ")
		scanner.Scan()
		choice, err := strconv.Atoi(scanner.Text())
		scanner.Err()
		if err != nil {
			fmt.Println("Invalid input. Please try again...")
			return err
		}

		switch choice {
		case 1:
			fmt.Printf("Choose mode [pve/regular/pvp-season]: ")
			scanner.Scan()
			newMode := scanner.Text()
			if newMode != "pve" && newMode != "regular" && newMode != "pvp-season" {
				fmt.Printf("Invalid mode... Please try again.\n")
				continue
			}
			newConfig.mode = newMode
			updateConfigDB("mode", newConfig.mode, _db)
			fmt.Printf("Mode updated successfully to %s\n", newConfig.mode)
		case 2:
			fmt.Printf("Choose a rate in milliseconds: ")
			scanner.Scan()
			newRate := scanner.Text()
			input, err := strconv.Atoi(newRate)
			if err != nil {
				fmt.Printf("Invalid rate... Please try again.\n")
				continue
			}
			newConfig.rate = time.Duration(input)
			updateConfigDB("rate", newConfig.rate, _db)
			fmt.Printf("Rate updated successfully to %v\n", newConfig.rate)
		case 3:
			fmt.Printf("Choose a price history limit: ")
			scanner.Scan()
			newLimit := scanner.Text()
			input, err := strconv.Atoi(newLimit)
			if err != nil {
				fmt.Printf("Invalid price history limit... Please try again.\n")
				continue
			}
			newConfig.price_history_limit = input
			updateConfigDB("price_history_limit", newConfig.price_history_limit, _db)
			fmt.Printf("Price history limit updated successfully to %d\n", newConfig.price_history_limit)
		case 4:
			fmt.Printf("Choose a profit margin: ")
			scanner.Scan()
			newMargin := scanner.Text()
			input, err := strconv.Atoi(newMargin)
			if err != nil {
				fmt.Printf("Invalid profit margin... Please try again.\n")
				continue
			}
			newConfig.profitMargin = input
			updateConfigDB("profitMargin", newConfig.profitMargin, _db)
			fmt.Printf("Profit margin updated successfully to %d\n", newConfig.profitMargin)
		case 5:
			fmt.Printf("Choose a price history retention: ")
			scanner.Scan()
			newRetain := scanner.Text()
			input, err := strconv.Atoi(newRetain)
			if err != nil {
				fmt.Printf("Invalid price history retention... Please try again.\n")
				continue
			}
			newConfig.retainRate = input
			updateConfigDB("retainRate", newConfig.retainRate, _db)
			fmt.Printf("Price history retention updated successfully to %d\n", newConfig.retainRate)
		case 0:
			return nil
		default:
			fmt.Printf("Invalid choice... Please try again.\n")
		}
	}
}


func priceSnapShot(db *sql.DB) error {
	if len(item_cache.cachedItems) == 0 {
		if err := collectItemData(db); err != nil {
			fmt.Println(err)
			return err
		}
	}

	if len(trader_cache.cachedTraders) == 0 {
		if err := collectTraderData(); err != nil {
			fmt.Println(err)
			return err
		}
	}

	if err := collectFleaPrices(db); err != nil {
		fmt.Println(err)
		return err
	}

	if err := retentionPolicyDB(newConfig.price_history_limit, db); err != nil {
		fmt.Println(err)
		return err
	}
	
	if err := calculateProfit(db); err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println("Calculations completed!")

	return nil
}

func commandProfits(_db *sql.DB) error {
	timer := time.NewTicker(50 * time.Millisecond)
	defer timer.Stop()

	if len(profitibleItems) == 0 {
		fmt.Println(len(item_cache.cachedItems))
		fmt.Println("There are no results. Try again later!")
		return nil
	}

	slices.SortFunc(profitibleItems, func(a, b goodItem) int {
		return cmp.Compare(b.profit, a.profit)
	})

	for i := 0; i < len(profitibleItems); i++ {
		fmt.Printf("Name: %s | Profit: %d | Trader Sell Price: {%s / %d}\n", profitibleItems[i].name, profitibleItems[i].profit, profitibleItems[i].trader, profitibleItems[i].sellPrice)
		<-timer.C
	}

	return nil
}

func commandFlea(_db *sql.DB) error {
	timer := time.NewTicker(15 * time.Millisecond)
	defer timer.Stop()

	fmt.Printf("Insert Item ID => ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	id := scanner.Text()
	scanner.Err()

	res, err := http.Get("https://json.tarkov.dev/" + newConfig.mode + "/prices/" + id)
	if err != nil {
		fmt.Printf("Oops, something went wrong...\nError: %s\n", err)
		return err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)

	if res.StatusCode > 299 {
		fmt.Printf("Status Code %v\n", res.StatusCode)
	}

	if err != nil {
		log.Fatal(err)
	}

	var price PriceResponse
	if err := json.Unmarshal(data, &price); err != nil {
		return err
	}

	for _, price := range price.Data[len(price.Data)-3:] {
		recordedTime := int64(price.Timestamp)
		t := time.UnixMilli(recordedTime).Format("2006-01-02 15:04:05.000")
		fmt.Printf("Listed Price Value: [%d]	|	Current Lowest Price: [%d]	|	Timestamp: %s\n", price.Price, price.PriceMin, t)
		<-timer.C
	}

	return nil
}

func commandItems(_db *sql.DB) error {
	timer := time.NewTicker(2 * time.Millisecond)
	defer timer.Stop()
	res, err := http.Get("https://json.tarkov.dev/" + newConfig.mode + "/items")
	if err != nil {
		fmt.Printf("Oops, something went wrong...\n Error: %s\n", err)
		return err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)

	if res.StatusCode > 299 {
		log.Fatalf("Status Code: %v", res.StatusCode)
	}

	if err != nil {
		log.Fatal(err)
	}

	var item ItemResponse
	if err := json.Unmarshal(data, &item); err != nil {
		return err
	}

	itemCount := 0

	for _, item := range item.Data.Items {
		var t string

		if len(item.Type) == 0 || item.Type[0] == "noFlea" {
			continue
		} else {
			t = item.Type[0]
			itemCount += 1
			item.Name = strings.ReplaceAll(item.Name, "-", " ")
			fmt.Printf("ID: %s | Name: %s | Type %s\n", item.ID, item.Name, t)
		}

		<-timer.C
	}

	fmt.Printf("Items found: %d\n", itemCount)

	return nil
}

func startRepl(db *sql.DB) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Tarkov => ")
		scanner.Scan()
		text := scanner.Text()
		scanner.Err()
		textSlice := cleanInput(text)

		if len(textSlice) == 0 {
			continue
		}

		matchKey := false
		for key := range commandRegistry {
			if textSlice[0] == key {
				fmt.Println(commandRegistry[key].description)
				commandRegistry[key].callback(db)
				matchKey = true
				break
			}
		}

		if !matchKey {
			fmt.Println("Unknown command")
		}
	}
}

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := createTableItems(db); err != nil {
		log.Fatal(err)
	}

	if err := createTablePrices(db); err != nil {
		log.Fatal(err)
	}

	if err := createTableConfig(db); err != nil {
		log.Fatal()
	}

	configCount, err := countConfigDB(db)
	if err != nil {
		log.Fatal(err)
	}

	if configCount == 0 {
		if err := insertConfigDB(db); err != nil {
			log.Fatal(err)
		}
	}

	if err := populateConfigDB(db); err != nil {
		log.Fatal(err)
	}

	dbCount, err := countDB(db)
	if err != nil {
		fmt.Println(err)
	}

	if dbCount > 0 {
		collectItemData(db)
		calculateProfit(db)
	}

	fmt.Println("Database connection successful!")
	/* possible future idea: create a function that will track if the 2hr timer fires to let to user they
	make another request that will also prevent them from making unnecessary requests*/
	welcomeMsg()
	startRepl(db)
}
