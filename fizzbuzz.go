package main

import (
    "fmt"
)

func makeRange(min, max int) []int {
    a := make([]int, max-min+1)
    for i := range a {
        a[i] = min + i
    }

    return a
}

func main() {
    numbers := makeRange(1, 100)

    for i := 0; i < len(numbers); i++ {
        fizzBuzz(numbers[i])
    }
}

func fizzBuzz(number int) {
    fizz := "fizz"
    buzz := "buzz"

    if number % 3 == 0 && number % 5 == 0 {
        fmt.Println(fizz, buzz)
    } else if number % 3 == 0 {
        fmt.Println(fizz)
    } else if number % 5 == 0 {
        fmt.Println(buzz)
    } else {
        fmt.Println(number)
    }
}
