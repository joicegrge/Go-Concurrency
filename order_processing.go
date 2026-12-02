package main

import (
	"fmt"
	"sync"
	"time"
)

// Order describes the items and current status of one customer's purchase.
type Order struct {
	OrderID      int    // Unique number used to identify this order.
	CustomerName string // Name of the customer who placed the order.
	ProductName  string // Name of the product being purchased.
	Quantity     int    // Number of units the customer ordered.
	Status       string // Current stage or final result of the order.
}

// OrderResult carries one order's final outcome back to main through a channel.
type OrderResult struct {
	OrderID int
	Status  string
}

// processOrder handles one order and sends its final status so main can summarize it.
func processOrder(order Order, results chan<- OrderResult, completed *int, completedMu *sync.Mutex) {
	// Stage 1: Mark receipt so the customer and order are identified before processing.
	fmt.Printf("Order %d received from %s.\n", order.OrderID, order.CustomerName)
	order.Status = "Received"

	// Stage 2: Simulate payment work; divisible-by-five IDs predictably fail.
	fmt.Printf("Processing payment for order %d...\n", order.OrderID)
	time.Sleep(100 * time.Millisecond)
	if order.OrderID%5 == 0 {
		order.Status = "Failed"
		fmt.Printf("Payment failed for order %d. Order stopped.\n", order.OrderID)
		// A failed payment must not proceed to confirmation or fulfillment.
		results <- OrderResult{OrderID: order.OrderID, Status: order.Status}
		return
	}

	// Stage 3: Confirm the order only after its payment succeeds.
	order.Status = "Confirmed"
	fmt.Printf("Order %d confirmed: %d x %s for %s.\n", order.OrderID, order.Quantity, order.ProductName, order.CustomerName)

	// Stage 4: Simulate fulfillment, then count the successfully completed order.
	time.Sleep(100 * time.Millisecond)
	order.Status = "Completed"
	fmt.Printf("Order %d completed.\n", order.OrderID)
	completedMu.Lock() // Multiple goroutines update this shared counter.
	*completed++
	completedMu.Unlock()

	// Send the final result so main can count successes and failures.
	results <- OrderResult{OrderID: order.OrderID, Status: order.Status}
}

func main() {
	orders := []Order{
		{OrderID: 1, CustomerName: "Ava", ProductName: "Notebook", Quantity: 2, Status: "Pending"},
		{OrderID: 2, CustomerName: "Liam", ProductName: "Headphones", Quantity: 1, Status: "Pending"},
		{OrderID: 3, CustomerName: "Mia", ProductName: "Coffee Mug", Quantity: 3, Status: "Pending"},
		{OrderID: 4, CustomerName: "Noah", ProductName: "Keyboard", Quantity: 1, Status: "Pending"},
		{OrderID: 5, CustomerName: "Emma", ProductName: "Backpack", Quantity: 1, Status: "Pending"},
		{OrderID: 6, CustomerName: "Oliver", ProductName: "Water Bottle", Quantity: 2, Status: "Pending"},
		{OrderID: 7, CustomerName: "Sophia", ProductName: "Desk Lamp", Quantity: 1, Status: "Pending"},
		{OrderID: 8, CustomerName: "Elijah", ProductName: "Mouse", Quantity: 2, Status: "Pending"},
		{OrderID: 9, CustomerName: "Isabella", ProductName: "T-shirt", Quantity: 4, Status: "Pending"},
		{OrderID: 10, CustomerName: "James", ProductName: "USB Cable", Quantity: 3, Status: "Pending"},
		{OrderID: 11, CustomerName: "Amelia", ProductName: "Monitor", Quantity: 1, Status: "Pending"},
		{OrderID: 12, CustomerName: "Lucas", ProductName: "Tablet Stand", Quantity: 1, Status: "Pending"},
		{OrderID: 13, CustomerName: "Harper", ProductName: "Running Shoes", Quantity: 1, Status: "Pending"},
		{OrderID: 14, CustomerName: "Benjamin", ProductName: "Webcam", Quantity: 1, Status: "Pending"},
		{OrderID: 15, CustomerName: "Evelyn", ProductName: "Phone Case", Quantity: 2, Status: "Pending"},
	}

	// Buffering one result per order lets senders finish even before main starts receiving.
	results := make(chan OrderResult, len(orders))
	var wg sync.WaitGroup
	var completed int
	var completedMu sync.Mutex

	for _, order := range orders {
		wg.Add(1) // Register each worker before launching its goroutine.
		// A separate goroutine lets each order move through its stages concurrently.
		go func(current Order) {
			defer wg.Done() // Tell the WaitGroup when this order worker has finished sending.
			processOrder(current, results, &completed, &completedMu)
		}(order) // Pass the order explicitly to avoid loop variable capture.
	}

	// Wait for every sender before closing; only main closes this channel.
	wg.Wait()
	close(results)

	// Receive every result and calculate successful and failed order totals.
	successful := 0
	failed := 0
	for result := range results {
		if result.Status == "Completed" {
			successful++
		} else if result.Status == "Failed" {
			failed++
		}
	}

	// Read the shared counter under its mutex just as we do when updating it.
	completedMu.Lock()
	totalCompleted := completed
	completedMu.Unlock()

	fmt.Println("\nOrder processing summary")
	fmt.Printf("Total orders: %d\n", len(orders))
	fmt.Printf("Successful orders: %d\n", successful)
	fmt.Printf("Failed orders: %d\n", failed)
	fmt.Printf("Total completed orders: %d\n", totalCompleted)
}
