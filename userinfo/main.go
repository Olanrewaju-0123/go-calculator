package main

import "fmt"

// not main() anymore, just a helper function
func printUserInfo() {
    var username string = "Ridwan"
    var age int = 25
    const isDev bool = true

    fmt.Println("Name:", username)
    fmt.Println("Age:", age)
    fmt.Println("Is Developer:", isDev)
}
