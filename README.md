# Go Concurrency – Practical Assignments

A collection of three Go programming exercises demonstrating concurrency with goroutines, channels, mutexes, WaitGroups, structs, and slices. The examples are beginner-friendly and use only Go's standard library.

## Project overview

| No. | Project | Main concepts |
| --- | --- | --- |
| 1 | Concurrent File Processing System | Goroutines, functions, slices, WaitGroup |
| 2 | Concurrent Bank Account Transactions | Structs, methods, goroutines, Mutex, WaitGroup |
| 3 | Concurrent Order Processing System | Structs, goroutines, channels, Mutex, WaitGroup |

## Technologies

- **Language:** Go
- **Concurrency:** Goroutines
- **Synchronization:** `sync.WaitGroup`, `sync.Mutex`
- **Communication:** Channels
- **Standard packages:** `fmt`, `sync`, `time`
- **External dependencies:** None

## Project structure

```text
Go-Concurrency/
├── main.go              # Question 1: Concurrent file processing
├── bank_account.go      # Question 2: Concurrent bank transactions
├── order_processing.go  # Question 3: Concurrent order processing
└── README.md            # Project documentation
```

Each Go source file has its own `main()` function. Run each assignment separately from the project directory.

## Question 1: Concurrent File Processing System

The program creates a slice of ten sample file names and launches a goroutine for each file. `processFile()` prints when processing starts and finishes, and uses `time.Sleep()` to simulate work. A `sync.WaitGroup` makes `main()` wait for every goroutine before it prints the total.

**Run:**

```bash
go run main.go
```

**Illustrative output:**

```text
Started processing file1.txt
Started processing report.pdf
Started processing data.csv
Completed processing report.pdf
Completed processing file1.txt
...
All files have been processed. Total files processed: 10
```

The order of start and completion messages may vary because files are processed concurrently.

## Question 2: Concurrent Bank Account Transactions

The program creates one shared `BankAccount` and launches ten goroutines to deposit and withdraw different amounts. The account's `sync.Mutex` protects the shared balance during deposits, withdrawals, and balance checks. Withdrawals check for sufficient funds while holding the lock. A WaitGroup ensures all transactions finish before the final balance is displayed.

**Run:**

```bash
go run bank_account.go
```

**Illustrative output:**

```text
Deposit of $120.00 successful. Balance: $620.00
Withdrawal of $200.00 successful. Balance: $420.00
Withdrawal of $500.00 unsuccessful: insufficient balance. Balance: $420.00
...
All transactions completed for Alex Morgan.
Current balance: $...
Final account balance: $...
```

Transaction order and intermediate balances may vary with goroutine scheduling.

## Question 3: Concurrent Order Processing System

The program creates 15 orders with unique IDs and launches a goroutine for each. Each order moves through receipt, payment processing, confirmation, and completion. Payment failures are simulated for order IDs divisible by five; failed orders stop before confirmation and completion.

A buffered channel carries each order's final result to `main()`. The WaitGroup waits for all workers before `main()` closes the channel and collects the results. A Mutex protects the shared counter of completed orders.

**Run:**

```bash
go run order_processing.go
```

**Illustrative output:**

```text
Order 1 received from Ava.
Processing payment for order 1...
Order 5 received from Emma.
Payment failed for order 5. Order stopped.
Order 1 confirmed: 2 x Notebook for Ava.
Order 1 completed.
...
Order processing summary
Total orders: 15
Successful orders: 12
Failed orders: 3
Total completed orders: 12
```

The order of processing messages may vary. Since only orders that complete successfully increment the counter, successful and completed totals match.

## Core Go concurrency concepts

### Goroutines

The `go` keyword starts a function in its own goroutine, allowing multiple tasks to make progress concurrently.

```go
go processFile("file1.txt")
```

### WaitGroup

A WaitGroup tracks goroutines so the main function can wait for them to finish. Call `Add()` before starting a goroutine, defer `Done()` inside it, and call `Wait()` before continuing.

```go
wg.Add(1)
go func() {
	defer wg.Done()
	// Perform concurrent work.
}()
wg.Wait()
```

### Channels

Channels let goroutines send values to other goroutines. In Question 3, workers send `OrderResult` values to a buffered channel, and `main()` receives them after all workers finish.

```go
ch := make(chan string)
go func() {
	ch <- "Processing completed"
}()
result := <-ch
fmt.Println(result)
```

### Mutex

A Mutex protects shared data when goroutines may read or update it concurrently. Lock before accessing the shared value and unlock when the protected operation is complete.

```go
mu.Lock()
counter++
mu.Unlock()
```

### Structs and methods

Structs group related data. Methods define operations on a struct, such as depositing into a `BankAccount` or updating an `Order`.

```go
type BankAccount struct {
	AccountHolder string
	balance       float64
}
```

## Getting started

1. Install Go.
2. Open a terminal in the project directory.
3. Run an assignment with one of the commands above.

Run one source file at a time because each contains its own `main()` function.

## Learning outcomes

- Create and coordinate goroutines.
- Use a WaitGroup to wait for concurrent work.
- Protect shared state with a Mutex.
- Communicate results with channels.
- Use structs and methods to organize related data and behavior.
- Apply synchronization to concurrent transaction and order-processing workflows.

## Screenshots 

<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/de8fcf8c-24f1-4da9-bd86-9d266c6e8647" />

<img width="1600" height="849" alt="image" src="https://github.com/user-attachments/assets/b45dea56-8604-4001-82c1-351d5dd91a59" />

<img width="1600" height="855" alt="image" src="https://github.com/user-attachments/assets/f672609e-cbef-4a5f-bc3e-f77fa5c494e0" />




## Author

**Joice George**  
MCA Postgraduate | Aspiring Software Developer  
GitHub: [joicegrge](https://github.com/joicegrge)

---

Developed as part of Go Concurrency Training and Practical Assessment.
