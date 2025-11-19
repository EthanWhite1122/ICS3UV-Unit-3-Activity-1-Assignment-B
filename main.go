/*
Author: Ethan White
Version: 1.0.0
Date: 25-11-19
Fileoverview: This program will find the cost per person of a meal including tax and tip
*/
package main

import "fmt"

func main() {

    // assign variables and constants
    var cost float64 = 315.99
    var people int16 = 5
    const HST float64 = 0.13
    const TIP float64 = 0.15

    // PROCESS
    
    // calculate the cost of tax alone
    var taxCost float64 = cost * HST

    // calculate the cost of tip alone
    var tipCost float64 = cost * TIP

    // calculate total cost
    var totalCost float64 = cost + tipCost + taxCost

    // calculate cost per person
    var personCost float64 = totalCost / float64(people)

    // OUTPUT
    fmt.Println("The subtotal of the meal is: $", cost)
    fmt.Println("The tax amount of the meal is: $", taxCost)
    fmt.Println("The tip amount of the meal is: $", tipCost)
    fmt.Println("The total cost of the meal is: $", totalCost)
    fmt.Println("The total cost per person is: $", personCost)

    fmt.Println("\nDone.")
}
