package modules

import (
	"fmt"
	"time"
)


// ======================================================
//  TIME FORMATTING & PARSING IN GO
// ======================================================
//
// Go uses a UNIQUE formatting system.
// Instead of using tokens like "YYYY-MM-DD", Go uses a
// *reference time*:
//
//   Mon Jan 2 15:04:05 MST 2006
//
// These numbers MUST be used exactly to define formats.
//
// BREAKDOWN:
//   2006 : year
//   01   : month
//   02   : day
//   15   : hour (24h)
//   03   : hour (12h)
//   04   : minute
//   05   : second
//   MST  : timezone
//
// Example format:
//   "2006-01-02 15:04:05"
//
// -----------------------------------------------------------------
//  FORMATTING  → time.Time  → string
//  PARSING     → string     → time.Time
// -----------------------------------------------------------------
//


func FormatParseTime() {

	// Get current time
	now := time.Now()

	// ======================================================
	// 1. FORMAT TIME → string
	// ======================================================

	// Full timestamp
	fmt.Println("Full format:", now.Format("2006-01-02 15:04:05"))

	// Date only
	fmt.Println("Date:", now.Format("2006-01-02"))

	// Time only
	fmt.Println("Time:", now.Format("15:04:05"))

	// 12-hour clock
	fmt.Println("12h Format:", now.Format("03:04 PM"))

	// Day name
	fmt.Println("Day:", now.Format("Monday"))

	// Custom with separators
	fmt.Println("Pretty:", now.Format("Jan 2, 2006 at 3:04pm"))


	// ======================================================
	// 2. PARSE STRING → time.Time
	// ======================================================

	// Define layout (MUST match the input format)
	layout := "2006-01-02 15:04:05"

	input := "2025-03-18 14:30:00"

	parsed, err := time.Parse(layout, input)
	if err != nil {
		fmt.Println("Parse error:", err)
	} else {
		fmt.Println("\nParsed time:", parsed)
	}


	// ======================================================
	// 3. PARSING WITH TIMEZONE (ParseInLocation)
	// ======================================================

	iran, _ := time.LoadLocation("Asia/Tehran")

	parsedIran, err := time.ParseInLocation(
		"2006-01-02 15:04",
		"2025-03-18 19:45",
		iran,
	)

	if err == nil {
		fmt.Println("\nParsed Tehran time:", parsedIran)
		fmt.Println("In UTC:", parsedIran.UTC())
	}


	// ======================================================
	// 4. COMMON FORMATS (READY TO USE)
	// ======================================================

	fmt.Println("\nRFC3339 Standard:", now.Format(time.RFC3339))
	fmt.Println("ANSIC:", now.Format(time.ANSIC))
	fmt.Println("UnixDate:", now.Format(time.UnixDate))
	fmt.Println("Kitchen:", now.Format(time.Kitchen))
	// RFC3339 is most used in APIs


	// ======================================================
	// 5. CUSTOM PARSING EXAMPLES
	// ======================================================

	// DD/MM/YYYY
	layoutDMY := "02/01/2006"
	t1, _ := time.Parse(layoutDMY, "15/07/2024")
	fmt.Println("\nParsed DD/MM/YYYY:", t1)

	// YYYY.MM.DD
	layoutDot := "2006.01.02"
	t2, _ := time.Parse(layoutDot, "2024.12.31")
	fmt.Println("Parsed YYYY.MM.DD:", t2)

	// Time with AM/PM
	layout12 := "03:04 PM"
	t3, _ := time.Parse(layout12, "07:55 PM")
	fmt.Println("Parsed 12h time:", t3)


	// ======================================================
	// 6. FORMAT & PARSE WITH MILLISECONDS
	// ======================================================

	layoutMs := "2006-01-02 15:04:05.000" // add .000 for ms

	withMS := now.Format(layoutMs)
	fmt.Println("\nWith milliseconds:", withMS)

	parsedMS, _ := time.Parse(layoutMs, withMS)
	fmt.Println("Parsed milliseconds:", parsedMS)


	// ======================================================
	// 7. CONVERT PARSED TIME → UNIX TIMESTAMP
	// ======================================================

	fmt.Println("\nParsed to Unix seconds:", parsed.Unix())
	fmt.Println("Parsed to Unix millis:", parsed.UnixMilli())


	// ======================================================
	// 8. ERROR CASE DEMO (Incorrect format)
	// ======================================================

	_, badErr := time.Parse("2006-01-02", "2025/03/18") // wrong format
	fmt.Println("\nIncorrect format:", badErr)
}
