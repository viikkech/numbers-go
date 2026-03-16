package main

import "fmt"

func main() {
    var x, p, y int
    fmt.Scan(&x, &p, &y)
    
    years := 0
    for x < y {
        x = x * (100 + p) / 100
        years++
    }
    
    fmt.Println(years)
}