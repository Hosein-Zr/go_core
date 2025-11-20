package modules

import (
	"fmt"
	"time"
)


// ======================================================
//  THE time PACKAGE IN GO
// ======================================================
//
// The time package handles:
//  - Dates and timestamps
//  - Formatting & parsing
//  - Durations (1s, 500ms, 48h, etc.)
//  - Timers and Tickers
//  - Timezones (important!)
//  - Differences between times
//
// Go's time formatting is UNIQUE:
//  You must use layout: "2006-01-02 15:04:05"
//  This exact date is used to SHOW how to format.
//


func TimeGolang() {

	// ======================================================
	//  1. GET CURRENT TIME
	// ======================================================

	now := time.Now()
	fmt.Println("Now:", now)
	fmt.Println("Year:", now.Year())
	fmt.Println("Month:", now.Month())
	fmt.Println("Day:", now.Day())
	fmt.Println("Hour:", now.Hour())
	fmt.Println("Minute:", now.Minute())
	fmt.Println("Second:", now.Second())



	// ======================================================
	//  2. FORMATTING TIME
	// ======================================================
	//
	// Go uses a fixed reference layout:
	//  2006-01-02 15:04:05
	// DO NOT change the numbers!
	//

	fmt.Println("\nFormatted:")
	fmt.Println(now.Format("2006-01-02 15:04:05"))
	fmt.Println(now.Format("02 Jan 2006"))
	fmt.Println(now.Format("Monday, 15:04"))



	// ======================================================
	//  3. PARSING TIME FROM STRING
	// ======================================================

	input := "2024-11-19 14:30:00"
	parsed, err := time.Parse("2006-01-02 15:04:05", input)
	if err != nil {
		panic(err)
	}
	fmt.Println("\nParsed time:", parsed)



	// ======================================================
	//  4. TIME DIFFERENCE (DURATION)
	// ======================================================

	later := now.Add(2 * time.Hour)
	duration := later.Sub(now)

	fmt.Println("\nDifference between times:", duration)
	fmt.Println("In minutes:", duration.Minutes())
	fmt.Println("In seconds:", duration.Seconds())



	// ======================================================
	//  5. ADD / SUBTRACT TIME
	// ======================================================

	fmt.Println("\nAdd 24 hours:", now.Add(24*time.Hour))
	fmt.Println("Add 30 minutes:", now.Add(30*time.Minute))
	fmt.Println("Subtract 10 seconds:", now.Add(-10*time.Second))



	// ======================================================
	//  6. CREATING A SPECIFIC DATE
	// ======================================================

	custom := time.Date(2025, time.January, 1, 8, 30, 0, 0, time.UTC)
	fmt.Println("\nCustom date:", custom)



	// ======================================================
	//  7. TIMEZONES (Very Important)
	// ======================================================

	iran, _ := time.LoadLocation("Asia/Tehran")
	usa, _ := time.LoadLocation("America/New_York")

	fmt.Println("\nTehran time:", now.In(iran))
	fmt.Println("New York time:", now.In(usa))



	// ======================================================
	//  8. TIMER (fires once after duration)
	// ======================================================

	timer := time.NewTimer(2 * time.Second)
	fmt.Println("\nWaiting for timer...")
	<-timer.C
	fmt.Println("Timer fired!")



	// ======================================================
	//  9. TICKER (repeats every duration)
	// ======================================================

	fmt.Println("\nTicker example (3 ticks):")
	ticker := time.NewTicker(1 * time.Second)

	count := 0
	for t := range ticker.C {
		fmt.Println("Tick at:", t)
		count++
		if count == 3 {
			ticker.Stop()
			break
		}
	}



	// ======================================================
	//  10. SLEEP
	// ======================================================

	fmt.Println("\nSleeping 1 second...")
	time.Sleep(1 * time.Second)
	fmt.Println("Awake!")
}
