package modules

import (
	"fmt"
	"time"
)


// ======================================================
//  WHAT IS EPOCH / UNIX TIME?
// ======================================================
//
// Epoch time = Unix time = number of seconds since:
//     January 1, 1970 00:00:00 UTC
//
// Go makes working with Unix timestamps very easy.
// Here we cover:
//   - Get current epoch time
//   - Convert epoch to time.Time
//   - Convert time.Time to epoch
//   - Milliseconds, nanoseconds
//   - Formatting and parsing epoch
//


func EpochGolang() {

	// ======================================================
	// 1. CURRENT UNIX TIMESTAMP
	// ======================================================

	now := time.Now()

	// Seconds since epoch
	sec := now.Unix()
	fmt.Println("Unix Seconds:", sec)

	// Milliseconds since epoch
	millis := now.UnixMilli()
	fmt.Println("Unix Milliseconds:", millis)

	// Nanoseconds since epoch
	nanos := now.UnixNano()
	fmt.Println("Unix Nanoseconds:", nanos)


	// ======================================================
	// 2. CONVERT UNIX → time.Time
	// ======================================================

	// Convert seconds
	fromSec := time.Unix(sec, 0)
	fmt.Println("\nFrom Unix seconds:", fromSec)

	// Convert milliseconds → use: seconds + leftover nanos
	fromMillis := time.UnixMilli(millis)
	fmt.Println("From Unix milliseconds:", fromMillis)

	// Convert nanoseconds → directly
	fromNanos := time.Unix(0, nanos)
	fmt.Println("From Unix nanoseconds:", fromNanos)


	// ======================================================
	// 3. CONVERT time.Time → UNIX
	// ======================================================

	fmt.Println("\nConvert time.Time → Unix:")
	fmt.Println("Seconds:", now.Unix())
	fmt.Println("Millisecond:", now.UnixMilli())
	fmt.Println("Nanosecond:", now.UnixNano())


	// ======================================================
	// 4. FORMAT UNIX TIMESTAMP TO HUMAN READABLE
	// ======================================================

	layout := "2006-01-02 15:04:05 MST"

	fmt.Println("\nFormatted time:", fromSec.Format(layout))


	// ======================================================
	// 5. PARSE HUMAN DATE → CONVERT TO UNIX
	// ======================================================

	str := "2025-03-15 12:30:00 UTC"

	parsed, err := time.Parse("2006-01-02 15:04:05 MST", str)
	if err != nil {
		panic(err)
	}

	fmt.Println("\nParsed:", parsed)
	fmt.Println("Parsed to Unix:", parsed.Unix())


	// ======================================================
	// 6. TIME ZONES & EPOCH
	// ======================================================
	//
	// IMPORTANT:
	// Unix timestamps are ALWAYS UTC.
	// Time zones only affect formatting, not number.
	//

	tehran, _ := time.LoadLocation("Asia/Tehran")

	fmt.Println("\nTehran Time:", now.In(tehran))
	fmt.Println("Tehran Unix seconds:", now.In(tehran).Unix()) // same number!


	// ======================================================
	// 7. ADD / SUBTRACT TIME USING EPOCH
	// ======================================================

	// Add 1 hour
	fmt.Println("\nAdd 1 hour using Epoch:", now.Add(1*time.Hour).Unix())

	// Subtract 1 day
	fmt.Println("Minus 1 day Epoch:", now.AddDate(0, 0, -1).Unix())


	// ======================================================
	// 8. CHECK TIME DIFFERENCE USING UNIX
	// ======================================================

	future := now.Add(5 * time.Hour).Unix()
	diffSec := future - sec

	fmt.Println("\nDifference in seconds:", diffSec)
	fmt.Println("Difference in hours:", diffSec/3600)


	// ======================================================
	// 9. CREATE DATE FROM YEAR/MONTH/DAY THEN GET UNIX
	// ======================================================

	custom := time.Date(2026, 2, 10, 9, 15, 0, 0, time.UTC)
	fmt.Println("\nCustom date:", custom)
	fmt.Println("Custom date Unix:", custom.Unix())
}
