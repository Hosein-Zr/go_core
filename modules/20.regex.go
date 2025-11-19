package modules

import (
	"fmt"
	"regexp"
)


// ======================================================
//  WHAT IS regexp IN GO?
// ======================================================
//
// Go uses the "regexp" package to work with regular expressions.
// A regular expression (regex) is a pattern used to match text.
//
// Steps:
//   1. Compile the pattern → regexp.Compile or regexp.MustCompile
//   2. Use methods like MatchString, FindString, ReplaceAllString, etc.
//
// Go uses RE2 regex engine → safe, fast, no backtracking.
//


// ======================================================
//  BASIC MATCHING
// ======================================================

func basicMatching() {
	fmt.Println("\n=== BASIC MATCHING ===")

	re := regexp.MustCompile(`hello`) // pattern: "hello"

	fmt.Println(re.MatchString("hello world"))   // true
	fmt.Println(re.MatchString("hi golang"))     // false
}


// ======================================================
//  CHARACTER CLASSES
// ======================================================
//
//  [a-z]  → lowercase letters
//  [0-9]  → digits
//  \w     → word chars (letters, digits, _)
//  \d     → digits
//  .      → any character
//

func charClasses() {
	fmt.Println("\n=== CHARACTER CLASSES ===")

	re := regexp.MustCompile(`[A-Za-z]+`)

	fmt.Println(re.FindString("123 abc 456")) // "abc"
}


// ======================================================
//  QUANTIFIERS
// ======================================================
//
//  +   → one or more
//  *   → zero or more
//  ?   → zero or one
//  {n} → exact count
//  {n,m} → range
//

func quantifiers() {
	fmt.Println("\n=== QUANTIFIERS ===")

	re := regexp.MustCompile(`go+`) // "g" + one or more "o"

	fmt.Println(re.FindString("gopher gooo golang")) // "gooo"
}


// ======================================================
//  FINDING MATCHES
// ======================================================
//
// FindString       → first match
// FindAllString    → all matches
// FindStringIndex  → start+end indexes
//

func findMatches() {
	fmt.Println("\n=== FIND MATCHES ===")

	re := regexp.MustCompile(`[0-9]+`)

	fmt.Println("First:", re.FindString("abc 123 def 456"))         // "123"
	fmt.Println("All:  ", re.FindAllString("abc 123 def 456", -1)) // ["123" "456"]
}


// ======================================================
//  CAPTURING GROUPS
// ======================================================
//
// Parentheses () capture parts of regex.
// FindStringSubmatch → full match + groups
//

func capturingGroups() {
	fmt.Println("\n=== CAPTURING GROUPS ===")

	re := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)

	match := re.FindStringSubmatch("email: test@gmail.com")

	// match[0] = full match
	// match[1] = group 1 (username)
	// match[2] = group 2 (domain)
	// match[3] = group 3 (tld)

	fmt.Println("Full :", match[0])
	fmt.Println("User :", match[1])
	fmt.Println("Domain:", match[2])
	fmt.Println("TLD   :", match[3])
}


// ======================================================
//  NAMED GROUPS
// ======================================================
//
// Syntax: (?P<Name>pattern)
//

func namedGroups() {
	fmt.Println("\n=== NAMED GROUPS ===")

	re := regexp.MustCompile(`(?P<user>\w+)@(?P<domain>\w+)\.(?P<tld>\w+)`)

	match := re.FindStringSubmatch("contact: alice@yahoo.com")
	names := re.SubexpNames()

	for i, value := range match {
		fmt.Printf("%s = %s\n", names[i], value)
	}
}


// ======================================================
//  REPLACE TEXT USING REGEX
// ======================================================
//
// ReplaceAllString
// ReplaceAllStringFunc
//

func replaceText() {
	fmt.Println("\n=== REPLACE TEXT ===")

	re := regexp.MustCompile(`[0-9]+`)
	fmt.Println(re.ReplaceAllString("Price: 200 USD", "XXX"))

	// Replace with function
	out := re.ReplaceAllStringFunc("100 200 300", func(s string) string {
		return "[" + s + "]"
	})

	fmt.Println(out) // "[100] [200] [300]"
}


// ======================================================
//  SPLIT STRING USING REGEX
// ======================================================

func splitText() {
	fmt.Println("\n=== SPLIT TEXT ===")

	re := regexp.MustCompile(`\s+`) // split by spaces
	fmt.Printf("%#v\n", re.Split("Go   is   great", -1))
}


// ======================================================
//  VALIDATION EXAMPLES
// ======================================================

// EMAIL VALIDATION
func validateEmail(email string) bool {
	re := regexp.MustCompile(`^[\w._%+-]+@[\w.-]+\.[A-Za-z]{2,}$`)
	return re.MatchString(email)
}

// PHONE VALIDATION
func validatePhone(phone string) bool {
	re := regexp.MustCompile(`^\+?[0-9]{10,15}$`)
	return re.MatchString(phone)
}

// STRONG PASSWORD VALIDATION
func validatePassword(p string) bool {
	// At least 1 digit, 1 lowercase, 1 uppercase, 8+ chars
	re := regexp.MustCompile(`^(?=.*[0-9])(?=.*[a-z])(?=.*[A-Z]).{8,}$`)
	return re.MatchString(p)
}


// ======================================================
//  MAIN (RUN EVERYTHING)
// ======================================================

func RegexGolang() {

	basicMatching()
	charClasses()
	quantifiers()
	findMatches()
	capturingGroups()
	namedGroups()
	replaceText()
	splitText()

	fmt.Println("\n=== VALIDATION ===")
	fmt.Println("Email:", validateEmail("ali@gmail.com"))
	fmt.Println("Phone:", validatePhone("+989123456789"))
	fmt.Println("Password Strong:", validatePassword("Aa123456"))
}
