package main

// ok so I watched a youtube video about testing in Go and apparently
// you just make a file ending in _test.go and it magically works??
// you run it with "go test" in the terminal, pretty cool honestly
// each test function has to start with "Test" (capital T) or Go ignores it

import (
	"testing" // this is the built-in Go testing package, no need to install anything
)

// =========================================================
// TESTS FOR: Transform()
// this is the big one that calls everything else
// I figured I should test the whole thing end-to-end too
// =========================================================

// TestTransform_BasicSentence just makes sure a normal sentence comes out fine
// don't want the function breaking stuff that's already correct
func TestTransform_BasicSentence(t *testing.T) {
	input := "hello world"
	expected := "hello world"
	got := Transform(input)

	// if it doesn't match, print a helpful message so I know what went wrong
	if got != expected {
		t.Errorf("BasicSentence failed: expected %q but got %q", expected, got)
	}
}

// TestTransform_FullPipeline tests that all the steps work together
// this is like... the most important test I think
func TestTransform_FullPipeline(t *testing.T) {
	// this has a command, punctuation issues, and an a/an problem all at once
	input := "i ate a apple and it was good ."
	expected := "i ate an apple and it was good."
	got := Transform(input)

	if got != expected {
		t.Errorf("FullPipeline failed: expected %q but got %q", expected, got)
	}
}

// TestTransform_EmptyString I wasn't sure what would happen with empty input
// turns out it just returns empty which makes sense I guess
func TestTransform_EmptyString(t *testing.T) {
	got := Transform("")
	if got != "" {
		t.Errorf("EmptyString failed: expected empty string but got %q", got)
	}
}

// =========================================================
// TESTS FOR: applyCase()
// this one's pretty simple, just 3 cases to handle
// =========================================================

// TestApplyCase_Upper checks that "up" makes everything uppercase
func TestApplyCase_Upper(t *testing.T) {
	got := applyCase("hello", "up")
	expected := "HELLO"

	if got != expected {
		t.Errorf("ApplyCase_Upper failed: expected %q but got %q", expected, got)
	}
}

// TestApplyCase_Lower checks that "low" makes everything lowercase
func TestApplyCase_Lower(t *testing.T) {
	got := applyCase("HELLO", "low")
	expected := "hello"

	if got != expected {
		t.Errorf("ApplyCase_Lower failed: expected %q but got %q", expected, got)
	}
}

// TestApplyCase_Cap checks that "cap" capitalizes just the first letter
// and lowercases the rest
func TestApplyCase_Cap(t *testing.T) {
	got := applyCase("hELLO", "cap")
	expected := "Hello"

	if got != expected {
		t.Errorf("ApplyCase_Cap failed: expected %q but got %q", expected, got)
	}
}

// TestApplyCase_EmptyWord make sure empty string doesn't crash anything
// I added this after I got a panic once lol, lesson learned
func TestApplyCase_EmptyWord(t *testing.T) {
	got := applyCase("", "cap")
	if got != "" {
		t.Errorf("ApplyCase_EmptyWord failed: expected empty string but got %q", got)
	}
}

// TestApplyCase_UnknownCmd if someone passes a weird command it should just
// return the word unchanged, not crash or do something random
func TestApplyCase_UnknownCmd(t *testing.T) {
	got := applyCase("hello", "fakecommand")
	expected := "hello"

	if got != expected {
		t.Errorf("ApplyCase_UnknownCmd failed: expected %q but got %q", expected, got)
	}
}

// =========================================================
// TESTS FOR: parseCmd()
// this one uses regex which I still don't fully understand
// but the tests helped me make sure it works right
// =========================================================

// TestParseCmd_Up makes sure (up) is recognized as the "up" command
func TestParseCmd_Up(t *testing.T) {
	cmd, n, ok := parseCmd("(up)")

	// ok should be true because this IS a valid command
	if !ok {
		t.Errorf("ParseCmd_Up failed: expected ok=true but got false")
	}
	if cmd != "up" {
		t.Errorf("ParseCmd_Up failed: expected cmd=%q but got %q", "up", cmd)
	}
	// no number provided so n should be 0
	if n != 0 {
		t.Errorf("ParseCmd_Up failed: expected n=0 but got %d", n)
	}
}

// TestParseCmd_CapWithNumber tests that (cap, 3) gives us cap and 3
func TestParseCmd_CapWithNumber(t *testing.T) {
	cmd, n, ok := parseCmd("(cap, 3)")

	if !ok {
		t.Errorf("ParseCmd_CapWithNumber failed: expected ok=true but got false")
	}
	if cmd != "cap" {
		t.Errorf("ParseCmd_CapWithNumber failed: expected cmd=%q but got %q", "cap", cmd)
	}
	if n != 3 {
		t.Errorf("ParseCmd_CapWithNumber failed: expected n=3 but got %d", n)
	}
}

// TestParseCmd_Low just double checking (low) works too
func TestParseCmd_Low(t *testing.T) {
	cmd, _, ok := parseCmd("(low)")

	if !ok {
		t.Errorf("ParseCmd_Low failed: expected ok=true")
	}
	if cmd != "low" {
		t.Errorf("ParseCmd_Low failed: expected %q but got %q", "low", cmd)
	}
}

// TestParseCmd_NotACommand a regular word should NOT be parsed as a command
// ok should come back false
func TestParseCmd_NotACommand(t *testing.T) {
	_, _, ok := parseCmd("hello")

	if ok {
		t.Errorf("ParseCmd_NotACommand failed: expected ok=false for regular word")
	}
}

// TestParseCmd_InvalidCommand something that kinda looks like a command but isn't
// (shout) isn't a real command so it should return false
func TestParseCmd_InvalidCommand(t *testing.T) {
	_, _, ok := parseCmd("(shout)")

	if ok {
		t.Errorf("ParseCmd_InvalidCommand failed: (shout) is not a real command, ok should be false")
	}
}

// =========================================================
// TESTS FOR: applyCommands()
// this is the tricky one with hex, bin, up, low, cap
// I had to test a bunch of different combos here
// =========================================================

// TestApplyCommands_UpCmd makes sure (up) uppercases the previous word
func TestApplyCommands_UpCmd(t *testing.T) {
	input := []string{"hello", "(up)"}
	expected := []string{"HELLO"}
	got := applyCommands(input)

	// helper function I wrote below checks if two slices match
	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_UpCmd failed: expected %v but got %v", expected, got)
	}
}

// TestApplyCommands_LowCmd checks that (low) lowercases the word before it
func TestApplyCommands_LowCmd(t *testing.T) {
	input := []string{"WORLD", "(low)"}
	expected := []string{"world"}
	got := applyCommands(input)

	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_LowCmd failed: expected %v but got %v", expected, got)
	}
}

// TestApplyCommands_CapWithCount tests (cap, 2) which should capitalize the last 2 words
func TestApplyCommands_CapWithCount(t *testing.T) {
	input := []string{"hello", "world", "(cap, 2)"}
	expected := []string{"Hello", "World"}
	got := applyCommands(input)

	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_CapWithCount failed: expected %v but got %v", expected, got)
	}
}

// TestApplyCommands_HexConversion checks that hex numbers get converted to decimal
// 1a in hex is 26 in decimal, I double checked this with a calculator
func TestApplyCommands_HexConversion(t *testing.T) {
	input := []string{"1a", "(hex)"}
	expected := []string{"26"}
	got := applyCommands(input)

	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_HexConversion failed: expected %v but got %v", expected, got)
	}
}

// TestApplyCommands_BinConversion checks binary to decimal
// 1010 in binary = 10 in decimal
// I remember this from computer science class!
func TestApplyCommands_BinConversion(t *testing.T) {
	input := []string{"1010", "(bin)"}
	expected := []string{"10"}
	got := applyCommands(input)

	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_BinConversion failed: expected %v but got %v", expected, got)
	}
}

// TestApplyCommands_NoCommands if there are no commands, words should come out the same
func TestApplyCommands_NoCommands(t *testing.T) {
	input := []string{"just", "normal", "words"}
	expected := []string{"just", "normal", "words"}
	got := applyCommands(input)

	if !slicesEqual(got, expected) {
		t.Errorf("ApplyCommands_NoCommands failed: expected %v but got %v", expected, got)
	}
}

// =========================================================
// TESTS FOR: fixPunctuation()
// spaces before punctuation = bad, spaces after = good
// =========================================================

// TestFixPunctuation_SpaceBeforePeriod the classic "hello ." problem
func TestFixPunctuation_SpaceBeforePeriod(t *testing.T) {
	got := fixPunctuation("hello .")
	expected := "hello."

	if got != expected {
		t.Errorf("FixPunctuation_SpaceBeforePeriod failed: expected %q but got %q", expected, got)
	}
}

// TestFixPunctuation_NoSpaceAfterComma "hello,world" should become "hello, world"
func TestFixPunctuation_NoSpaceAfterComma(t *testing.T) {
	got := fixPunctuation("hello,world")
	expected := "hello, world"

	if got != expected {
		t.Errorf("FixPunctuation_NoSpaceAfterComma failed: expected %q but got %q", expected, got)
	}
}

// TestFixPunctuation_MultipleSpaces what if there are multiple spaces before punctuation
// it should still fix it
func TestFixPunctuation_MultipleSpaces(t *testing.T) {
	got := fixPunctuation("hello   !")
	expected := "hello!"

	if got != expected {
		t.Errorf("FixPunctuation_MultipleSpaces failed: expected %q but got %q", expected, got)
	}
}

// TestFixPunctuation_AlreadyCorrect if punctuation is already fine, don't mess it up
func TestFixPunctuation_AlreadyCorrect(t *testing.T) {
	got := fixPunctuation("hello, world.")
	expected := "hello, world."

	if got != expected {
		t.Errorf("FixPunctuation_AlreadyCorrect failed: expected %q but got %q", expected, got)
	}
}

// TestFixPunctuation_Exclamation just making sure ! works too, not just . and ,
func TestFixPunctuation_Exclamation(t *testing.T) {
	got := fixPunctuation("wow !")
	expected := "wow!"

	if got != expected {
		t.Errorf("FixPunctuation_Exclamation failed: expected %q but got %q", expected, got)
	}
}

// =========================================================
// TESTS FOR: fixQuotes()
// single quotes with spaces inside should get trimmed
// =========================================================

// TestFixQuotes_SpacesInsideQuotes the main thing this function does
func TestFixQuotes_SpacesInsideQuotes(t *testing.T) {
	got := fixQuotes("' hello world '")
	expected := "'hello world'"

	if got != expected {
		t.Errorf("FixQuotes_SpacesInsideQuotes failed: expected %q but got %q", expected, got)
	}
}

// TestFixQuotes_NoSpaces if the quotes are already fine, leave them alone
func TestFixQuotes_NoSpaces(t *testing.T) {
	got := fixQuotes("'hello world'")
	expected := "'hello world'"

	if got != expected {
		t.Errorf("FixQuotes_NoSpaces failed: expected %q but got %q", expected, got)
	}
}

// TestFixQuotes_NoQuotes if there aren't any quotes at all, nothing should change
func TestFixQuotes_NoQuotes(t *testing.T) {
	got := fixQuotes("just a normal sentence")
	expected := "just a normal sentence"

	if got != expected {
		t.Errorf("FixQuotes_NoQuotes failed: expected %q but got %q", expected, got)
	}
}

// =========================================================
// TESTS FOR: fixAtoAn()
// "a" before vowel/h should become "an"
// =========================================================

// TestFixAtoAn_BeforeVowel the most basic case: "a apple" -> "an apple"
func TestFixAtoAn_BeforeVowel(t *testing.T) {
	got := fixAtoAn("a apple")
	expected := "an apple"

	if got != expected {
		t.Errorf("FixAtoAn_BeforeVowel failed: expected %q but got %q", expected, got)
	}
}

// TestFixAtoAn_BeforeH words starting with h should also use "an"
// "a hour" sounds wrong, "an hour" sounds right
func TestFixAtoAn_BeforeH(t *testing.T) {
	got := fixAtoAn("a hour")
	expected := "an hour"

	if got != expected {
		t.Errorf("FixAtoAn_BeforeH failed: expected %q but got %q", expected, got)
	}
}

// TestFixAtoAn_BeforeConsonant "a banana" should stay "a banana", not "an banana"
func TestFixAtoAn_BeforeConsonant(t *testing.T) {
	got := fixAtoAn("a banana")
	expected := "a banana"

	if got != expected {
		t.Errorf("FixAtoAn_BeforeConsonant failed: expected %q but got %q", expected, got)
	}
}

// TestFixAtoAn_CapitalA capital "A" should become capital "An" not lowercase "an"
func TestFixAtoAn_CapitalA(t *testing.T) {
	got := fixAtoAn("A elephant")
	expected := "An elephant"

	if got != expected {
		t.Errorf("FixAtoAn_CapitalA failed: expected %q but got %q", expected, got)
	}
}

// TestFixAtoAn_AlreadyAn if it already says "an" we shouldn't double-change it
// "an apple" should stay "an apple"
func TestFixAtoAn_AlreadyAn(t *testing.T) {
	got := fixAtoAn("an apple")
	expected := "an apple"

	if got != expected {
		t.Errorf("FixAtoAn_AlreadyAn failed: expected %q but got %q", expected, got)
	}
}

// TestFixAtoAn_NoA if there's no "a" in the sentence, nothing should change at all
func TestFixAtoAn_NoA(t *testing.T) {
	got := fixAtoAn("the cat sat")
	expected := "the cat sat"

	if got != expected {
		t.Errorf("FixAtoAn_NoA failed: expected %q but got %q", expected, got)
	}
}

// =========================================================
// HELPER FUNCTIONS
// I needed a way to compare two string slices because Go doesn't
// have a built-in == for slices, which is kind of annoying tbh
// =========================================================

// slicesEqual checks if two string slices have the same elements in the same order
// returns true if they match, false if they don't
// I had to write this myself because you can't just do slice1 == slice2 in Go :(
func slicesEqual(a, b []string) bool {
	// if they have different lengths they definitely aren't equal
	if len(a) != len(b) {
		return false
	}

	// check each element one by one
	for i := range a {
		if a[i] != b[i] {
			return false // found a mismatch, stop immediately
		}
	}

	// if we got through the whole loop without returning false, they match!
	return true
}
