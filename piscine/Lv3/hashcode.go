//  Rules recap

// For each character in the string:

// Take its ASCII value

// Add the length of the string

// Apply modulo 127

// If the result is unprintable, add 33

// Convert back to a character and build the new string

// 👉 Printable ASCII characters are from 33 to 126


package piscine
import (
)

func HashCode(dec string) string {                          

if dec == "" {
return ""

}

result := ""
length := len(dec)

for _, ch := range dec {

 hash := (int(ch) + length) % 127

    if hash < 32 {
        hash = hash +33
    }

        result +=  string(rune(hash))
}

return result

}


