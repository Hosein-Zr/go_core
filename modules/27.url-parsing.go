package modules

import (
	"fmt"
	"net/url"
)


// ======================================================
//  URL PARSING IN GO (net/url)
// ======================================================
//
// The net/url package lets you:
//
//   ✔ Parse a URL string
//   ✔ Access scheme, host, port, path, query params
//   ✔ Build URLs
//   ✔ Encode/Decode query parameters
//   ✔ Check components safely
//
// This file explains EVERYTHING clearly.
//


func URLParsGolang() {

	// ======================================================
	// 1. PARSE A URL STRING
	// ======================================================

	raw := "https://example.com:8080/users/profile?id=123&token=abc#section1"

	// url.Parse returns a *url.URL object
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}

	fmt.Println("Full URL:", u.String())


	// ======================================================
	// 2. ACCESS URL PARTS
	// ======================================================

	fmt.Println("\n--- URL Parts ---")
	fmt.Println("Scheme:", u.Scheme)         // "https"
	fmt.Println("Host:", u.Host)             // "example.com:8080"
	fmt.Println("Hostname:", u.Hostname())   // "example.com"
	fmt.Println("Port:", u.Port())           // "8080"
	fmt.Println("Path:", u.Path)             // "/users/profile"
	fmt.Println("Fragment:", u.Fragment)     // "section1"


	// ======================================================
	// 3. PARSE QUERY PARAMETERS
	// ======================================================

	// Query() returns url.Values → map[string][]string
	q := u.Query()

	fmt.Println("\n--- Query Parameters ---")
	fmt.Println("id:", q.Get("id"))          // "123"
	fmt.Println("token:", q.Get("token"))    // "abc"

	// Contains checks
	fmt.Println("Has 'id'?", q.Has("id"))
	fmt.Println("Has 'email'?", q.Has("email"))


	// ======================================================
	// 4. LOOP THROUGH ALL QUERY KEYS
	// ======================================================

	fmt.Println("\n--- All Query keys ---")
	for key, values := range q {
		for _, v := range values {
			fmt.Printf("%s = %s\n", key, v)
		}
	}


	// ======================================================
	// 5. MODIFY QUERY PARAMETERS
	// ======================================================

	q.Set("token", "NEW_TOKEN")
	q.Add("role", "admin")
	q.Add("role", "editor")

	// Must encode back to string
	u.RawQuery = q.Encode()

	fmt.Println("\nUpdated URL:", u.String())


	// ======================================================
	// 6. BUILDING A URL MANUALLY
	// ======================================================

	newURL := &url.URL{
		Scheme:   "https",
		Host:     "api.yoursite.com",
		Path:     "/v1/users",
		Fragment: "top",
	}

	// Add query parameters
	params := url.Values{}
	params.Add("page", "1")
	params.Add("limit", "20")

	newURL.RawQuery = params.Encode()

	fmt.Println("\nBuilt URL:", newURL.String())


	// ======================================================
	// 7. URL ENCODING & DECODING
	// ======================================================

	// Encode special characters
	text := "hello world + golang"
	encoded := url.QueryEscape(text)
	decoded, _ := url.QueryUnescape(encoded)

	fmt.Println("\nEncoded:", encoded)
	fmt.Println("Decoded:", decoded)


	// ======================================================
	// 8. RELATIVE URL RESOLUTION
	// ======================================================

	base, _ := url.Parse("https://example.com/users/")

	relative, _ := url.Parse("../admin/settings")

	resolved := base.ResolveReference(relative)

	fmt.Println("\nResolved URL:", resolved.String())
}
