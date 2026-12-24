package main

import "fmt"

func exercises() []string {
	var zeroInt int
	var zeroFloat float64
	var zeroString string
	var zeroBool bool
	var zeroRune rune
	inferred := "short declaration"
	const answer = 42
	const (
		first = iota
		second
		third
	)
	pi := 3.14
	intFromFloat := int(pi)
	floatFromInt := float64(intFromFloat)
	text := "Go gopher"
	textBytes := []byte(text)
	textRunes := []rune(text)
	fromBytes := string(textBytes)
	fromRunes := string(textRunes)
	const typedInt int32 = 100
	untypedNumber := typedInt + 28

	return []string{
		fmt.Sprintf("zero int: %T %v", zeroInt, zeroInt),
		fmt.Sprintf("zero float64: %T %v", zeroFloat, zeroFloat),
		fmt.Sprintf("zero string: %T %q", zeroString, zeroString),
		fmt.Sprintf("zero bool: %T %v", zeroBool, zeroBool),
		fmt.Sprintf("zero rune: %T %d", zeroRune, zeroRune),
		fmt.Sprintf("inferred: %T %s", inferred, inferred),
		fmt.Sprintf("constant answer: %d", answer),
		fmt.Sprintf("iota: %d %d %d", first, second, third),
		fmt.Sprintf("float64 -> int: %f -> %d", pi, intFromFloat),
		fmt.Sprintf("int -> float64: %d -> %f", intFromFloat, floatFromInt),
		fmt.Sprintf("string -> []byte -> string: %q -> %x -> %q", text, textBytes, fromBytes),
		fmt.Sprintf("string -> []rune -> string: %q -> %U -> %q", text, textRunes, fromRunes),
		fmt.Sprintf("typed constant: %T %d", typedInt, typedInt),
		fmt.Sprintf("constant arithmetic: %d", untypedNumber),
		fmt.Sprintf("explicit rune conversion: %U -> %q", 'A', string(rune('A'))),
	}
}

func runeCount(s string) int {
	return len([]rune(s))
}

func main() {
	for i, line := range exercises() {
		fmt.Printf("%02d. %s\n", i+1, line)
	}
	fmt.Printf("rune count of %q: %d\n", "Go 语言", runeCount("Go 语言"))
}
