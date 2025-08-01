package main

import (
	"fmt"
	"math/rand"
)

// Use October 13, 2020 as the departure date for all tickets. Mars will be 62,100,000 km away from Earth at the time.
const distance = 62100000

func main() {
	companyCount := 3
	spacelineCompanyInt := 0
	spacelineCompanyName := "Space Adventures"

	minSpeed := 16
	maxSpeed := 30
	speed := 0
	distanceTraveledPerDay := 0
	totalDaysToReachMars := 0

	basePrice := 36
	price := 0

	tripTypeCount := 2
	tripTypeInt := 0
	tripType := "One-Way"

	fmt.Printf("%-20v %10v %15v %10v\n", "Spaceline", "Days", "Trip-type", "Price")
	for i := 0; i < 60; i++ {
		fmt.Printf("=")
	}
	fmt.Printf("\n")

	for count := 10; count > 0; count-- {
		//For each ticket, randomly select one of the following spacelines: Space Adventures, SpaceX, or Virgin Galactic.
		spacelineCompanyInt = rand.Intn(companyCount)
		switch spacelineCompanyInt {
		case 0:
			spacelineCompanyName = "Space Adventures"
		case 1:
			spacelineCompanyName = "SpaceX"
		case 2:
			spacelineCompanyName = "Virgin Galactic"
		}

		//Randomly choose the speed the ship will travel, from 16 to 30 km/s.
		speed = rand.Intn(maxSpeed-minSpeed) + minSpeed
		distanceTraveledPerDay = speed * 24
		totalDaysToReachMars = distance / distanceTraveledPerDay

		//Make faster ships more expensive, ranging in price from $36 million to $50 million.
		price = basePrice + (speed - minSpeed)

		//Double the price for round trips.
		tripTypeInt = rand.Intn(tripTypeCount)
		if tripTypeInt > 0 {
			tripType = "Round-trip"
			price *= 2
		} else {
			tripType = "One-way"
		}

		fmt.Printf("%-20v %10v %15v %6s%3v \n", spacelineCompanyName, totalDaysToReachMars, tripType, "$", price)
	}

}
