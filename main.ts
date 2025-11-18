/**
 * @author Ethan White
 * @version 1.0.0
 * @Date 25-11-18
 * @fileoverview this code will find the cost per person at a restaurnt 
 */

// Set the variables
let mealCost = 315.99;
let people = 5; 

// Rates
let hstRate = 0.13;
let tipRate = 0.15;

// Calculations
let taxAmount = mealCost * hstRate;
let tipAmount = mealCost * tipRate;
let totalCost = mealCost + taxAmount + tipAmount;
let costPerPerson = totalCost / people;

//output
console.log("The cost of the meal is " + mealCost)
console.log("The 13% tax on the meal is " + taxAmount)
console.log("The 15% tip rate adds" + tipAmount + "to the cost")
console.log("The total cost is:" + totalCost)
console.log("The cost per person is " + costPerPerson)

console.log("\nDone.")