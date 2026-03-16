package main

import "fmt"

func main() {
    var num1, num2 int
    fmt.Scan(&num1, &num2)
    
    str1 := fmt.Sprintf("%d", num1)
    str2 := fmt.Sprintf("%d", num2)

    first := true
    for i := 0; i < len(str1); i++ {
        for j := 0; j < len(str2); j++ {
            if str1[i] == str2[j] {
                if !first {
                    fmt.Print(" ")
                }
                fmt.Print(string(str1[i]))
                first = false
                break
            }
        }
    }
    
    if first {
        fmt.Println()
    }
}