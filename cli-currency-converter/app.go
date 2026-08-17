package main

import (
	"flag"
	"fmt"
)

type ConversionInfo struct {
	TargetCode string
	Multiplier float64
}

var conversionRatios = map[string]map[string]float64{
	"USD": {
		"EUR": 69.0,
		"INR": 100.0,
	},
}

func main() {
	fmt.Println("Welcome to CLI Currency Converter")
	
	amount := flag.Float64("amount", 0, "The amount to be converted")
	currencyCode := flag.String("currencyCode", "USD", "Current currency code")
	targetCurrencyCode := flag.String("targetCurrencyCode", "EUR", "Target currency code")

	flag.Parse()

	if isHelpFlagSet() {
		printHelpCommands()
		return
	}

	finalAmount := *amount * getConversionMultipler(*currencyCode, *targetCurrencyCode)
	fmt.Printf("Your printed amount is: %.2f %s \n", finalAmount, *targetCurrencyCode)
}

func printHelpCommands(){
	fmt.Println("Flags to pass with this command:")
	fmt.Println("--help : prints helpful isntructions")
	fmt.Println("--amount : The amount which needs to be converted")
	fmt.Println("--currencyCode : The currency code of amount enetered above")
	fmt.Println("--currencyCode : The currency code into which the amount enetered above needs to be converted")
	fmt.Println("Sample usage: go run app.go --amount=100 --currencyCode=USD --targetCurrency=EUR")
}

func isHelpFlagSet() bool{
	found := false
	flag.Visit(func(f *flag.Flag){
		if f.Name == "help"{
			found = true
		}
	})

	// no flag -> print help command
	if flag.NFlag() == 0 {
		found = true
	}
	
	return found
}

func getConversionMultipler(currentCurrencyCode string, targetCurrencyCode string) float64 {
	// outer lookup
	currenyConversionMultiplers, doesCurrCurrencyExists := conversionRatios[currentCurrencyCode]
	// inner lookup
	conversionMultipler, doesTargetCurrExists := currenyConversionMultiplers[targetCurrencyCode]
	
	if(!doesTargetCurrExists || !doesCurrCurrencyExists){
		return 0.0
	}

	return conversionMultipler
}