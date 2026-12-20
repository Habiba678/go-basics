/*

// DE: Hauptpaket des Programms.
// EN: Main package of the program.

package main

// DE: Mit import importieren wir Pakete.
// EN: The import keyword is used to import packages.

import (
    // DE: Mit dem Paket fmt können wir Texte und Werte formatiert ausgeben.
    // EN: The fmt package allows us to print formatted text and values.

    "fmt"
)

// DE: func ist das Schlüsselwort zur Deklaration einer Funktion.
// EN: func is the keyword used to declare a function.

// DE: main ist der Name der Hauptfunktion.
// EN: main is the name of the main function.

// DE: Die Hauptfunktion wird beim Programmstart automatisch aufgerufen.
// EN: The main function is called automatically when the program starts.

// DE: () sind die runden Klammern für die Parameter.
// EN: () are the parentheses used for parameters.

// DE: {} sind die geschweiften Klammern. Darin steht der Code der Funktion.
// EN: {} are the curly braces that contain the function body.

func main() {

}

// DE: Eine Variable deklarieren.
// EN: Declare a variable.

var

// DE: Kurze Variablendeklaration.
// EN: Short variable declaration.

:=

// DE: Einer Variable einen Wert zuweisen.
// EN: Assign a value to a variable.

=

// DE: Zeichenkette (Text).
// EN: String (text).

string

// DE: Ganzzahl.
// EN: Integer.

int

// DE: Gleitkommazahl.
// EN: Floating-point number.

float64

// DE: Wahrheitswert (wahr oder falsch).
// EN: Boolean value (true or false).

bool

// DE: Variablen ohne Anfangswert erhalten automatisch
// einen Standardwert ihres Datentyps.

// EN: Variables declared without an initial value
// automatically receive the zero value of their type.

var alter int       // 0
var preis float64   // 0.0
var name string     // ""
var aktiv bool      // false

// DE: Eine Konstante kann nach ihrer Deklaration nicht verändert werden.
// EN: A constant cannot be changed after its declaration.

const pi float64 = 3.14

// DE: Das ist erlaubt, weil alter eine Variable ist.
// EN: This is allowed because alter is a variable.

var alter int = 20
alter = 21

// DE: Beispiel 2.
// EN: Example 2.

const monate int = 12

// DE: Übungsaufgaben.
// EN: Practice exercises.

const land string = "Deutschland"
const stunden int = 24

// DE: Rechenoperatoren werden für mathematische Berechnungen verwendet.
// EN: Arithmetic operators are used for mathematical calculations.

// DE: Addition – zwei Werte werden addiert.
// EN: Addition – two values are added.

var ergebnis int = 10 + 5 // 15

// DE: Subtraktion – ein Wert wird von einem anderen abgezogen.
// EN: Subtraction – one value is subtracted from another.

var differenz int = 20 - 8 // 12

// DE: Multiplikation – zwei Werte werden multipliziert.
// EN: Multiplication – two values are multiplied.

var produkt int = 6 * 4 // 24

// DE: Division – ein Wert wird durch einen anderen geteilt.
// EN: Division – one value is divided by another.

var quotient int = 20 / 4 // 5

// DE: Modulo – ermittelt den Rest einer ganzzahligen Division.
// EN: Modulo – calculates the remainder of an integer division.

var rest int = 10 % 3 // 1

// DE: Vergleichsoperatoren vergleichen zwei Werte miteinander.
// Das Ergebnis ist ein boolescher Wert (true oder false).

// EN: Comparison operators compare two values.
// The result is a Boolean value (true or false).

// DE: Gleich.
// EN: Equal to.

var gleich bool = 10 == 10 // true

// DE: Ungleich.
// EN: Not equal to.

var ungleich bool = 10 != 5 // true
var ungleich1 bool = 25 != 25 // false
var ungleich2 bool = 15 != 20 // true

// DE: Prüft, ob der linke Wert größer als der rechte Wert ist.
// EN: Checks whether the left value is greater than the right value.

var groesser bool = 20 > 10 // true

// DE: Prüft, ob der linke Wert kleiner als der rechte Wert ist.
// EN: Checks whether the left value is less than the right value.

var kleiner bool = 15 < 8 // false

// DE: Prüft, ob der linke Wert größer oder gleich dem rechten Wert ist.
// EN: Checks whether the left value is greater than or equal to the right value.

var groesserGleich bool = 20 >= 20 // true

// DE: Prüft, ob der linke Wert kleiner oder gleich dem rechten Wert ist.
// EN: Checks whether the left value is less than or equal to the right value.

var kleinerGleich bool = 15 <= 20 // true

// DE: Logische Operatoren verknüpfen oder negieren boolesche Werte.
// EN: Logical operators combine or negate Boolean values.

// DE: Operator && (UND) – beide Bedingungen müssen wahr sein.
// EN: Operator && (AND) – both conditions must be true.

var ergebnis bool = 10 > 5 && 20 > 15 // true
var ergebnis2 bool = 10 > 5 && 8 > 20 // false
var ergebnis3 bool = 5 == 5 && 30 >= 20 // true

// DE: Operator || (ODER) – mindestens eine Bedingung muss wahr sein.
// EN: Operator || (OR) – at least one condition must be true.

var oder bool = 10 > 5 || 8 > 20 // true
var oder2 bool = 5 > 10 || 20 == 20 // true
var oder3 bool = 8 > 15 || 10 == 20 // false

// DE: Operator ! (NICHT) – kehrt einen booleschen Wert um.
// EN: Operator ! (NOT) – reverses a Boolean value.

var aktiv bool = !true // false
var ergebnis bool = !false // true
var test bool = !(10 > 5) // false
var test2 bool = !(5 > 10) // true

// DE: if prüft, ob eine Bedingung wahr ist.
// EN: if checks whether a condition is true.

// DE: else if prüft eine weitere Bedingung,
// wenn die vorherigen Bedingungen falsch sind.

// EN: else if checks another condition
// when the previous conditions are false.

// DE: else wird ausgeführt, wenn keine
// der vorherigen Bedingungen zutrifft.

// EN: else is executed when none
// of the previous conditions are true.

var alter int = 20

if alter >= 18 {
    fmt.Println("Volljährig")
} else {
    fmt.Println("Minderjährig")
}

// Ausgabe / Output: Volljährig

var punkt int = 75

if punkt >= 50 {
    fmt.Println("Bestanden")
} else {
    fmt.Println("Nicht Bestanden")
}

// Ausgabe / Output: Bestanden

// DE: Eine Funktionsdeklaration legt fest,
// was eine Funktion machen soll.

// EN: A function declaration defines
// what a function should do.

// DE: Ein Funktionsaufruf führt den Code
// innerhalb einer Funktion aus.

// EN: A function call executes the code
// inside a function.

// DE: Die Reihenfolge der Funktionsdeklarationen
// spielt in Go keine Rolle.

// EN: The order of function declarations
// does not matter in Go.

*/

package main

import (
	"fmt"
)

// DE: Hauptfunktion und Einstiegspunkt des Programms.
// EN: Main function and entry point of the program.

func main() {
	fmt.Println("Hello Welt")

	// DE: Funktionsaufrufe.
	// EN: Function calls.

	pruefung()
	temperatur()
	dayOfWeek()
	trafficLight()
	countNumbers()
	printNumubers()
	showPerson("David", 25)
	showResult()
	showProduct()
	showName()
	showCities()
	showNumbers()
	showArray()
	showColors()
}

// DE: Diese Funktion bewertet ein Prüfungsergebnis
// anhand der erreichten Punktzahl.

// EN: This function evaluates an exam result
// based on the number of points achieved.

func pruefung() {
	var punkte = 75

	if punkte >= 90 {
		fmt.Println("sehr gut")
	} else if punkte >= 50 {
		fmt.Println("Bestanden")
	} else {
		fmt.Println("Nicht Bestanden")
	}
}

// DE: Diese Funktion bewertet die Temperatur
// anhand verschiedener Bedingungen.

// EN: This function evaluates the temperature
// based on different conditions.

func temperatur() {
	var grad int = 25

	if grad >= 30 {
		fmt.Println("Heiß")
	} else if grad >= 20 {
		fmt.Println("warm")
	} else {
		fmt.Println("kalt")
	}
}

//DE: switch ermöglich eine Fallunterscheidung.
//EN: switch allows branching based on different cases.

//DE: case definiert einen möglichen Fall.
//EN: case definse a possible case.

//DE: default wird ausgeführt, wenn kein Fall zutrifft.
//EN: default is executed when no case matches.

func dayOfWeek() {
	var day int = 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("other day")

	}
}

func trafficLight() {
	var color int = 5
	switch color {
	case 1:
		fmt.Println("Red")
	case 2:
		fmt.Println("Yellow")
	case 3:
		fmt.Println("Green")
	default:
		fmt.Println("invalid color")
	}
}

// DE: Eine for-schleife wiederholt einen Codeblock.
// EN: A for loop repeats a block of code.

func countNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}

func printNumubers() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
}

/*
	func showAge(age int) {
		fmt.Println("Your age is", age)

}
*/
func showPerson(name string, age int) {
	fmt.Println(name, "is", age, "years old")

}

// DE: return gibt einen Wert aus einer Funktion zurück.
// EN: return returns a value from a function.
func add(a int, b int) int {
	return a + b

}
func showResult() {
	result := add(3, 5)
	fmt.Println(result)
}

func multiply(a int, b int) int {
	return a * b
}

func showProduct() {
	results := multiply(6, 4)
	fmt.Println(results)
}

// DE: for range durchläuft die Elemente einer Datensammlung.
// EN: for range iterates over the elements of a collection.

func showName() {
	names := []string{"David", "Thomas", "Alex"}
	for _, name := range names {
		fmt.Println(name)
	}
}

func showCities() {
	city := []string{"Bielefeld", "Berlin", "Hamburg", "München"}
	for index, cities := range city {
		fmt.Println(index, cities)

	}
}

func showNumbers() {
	nambers := []int{10, 20, 30, 40}
	for _, namber := range nambers {
		fmt.Println(namber)
	}
}

// DE: Ein Array speichert eine feste Anzahl von
// Elementen desselben Datentyps.
// EN: An array stores a fixed number of
// elements of the same data type.

func showArray() {
	numbers := [3]int{10, 20, 30}
	fmt.Println(numbers)

}

func showColors() {
	colors := [4]string{"Red", "Blue", "Green", "Yellow"}
	fmt.Println(colors[1])
	fmt.Println(colors[3])
}
