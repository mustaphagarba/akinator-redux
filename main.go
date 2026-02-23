package main

import (
	"bufio"
	"fmt"
	"os"
)

const maxQuestions = 20

func main() {

	reader := bufio.NewReader(os.Stdin)

	printBanner()

	for {
		playGame(reader)

		fmt.Print("\n🔄  Play again? (yes/no): ")
		again := readLine(reader)
		if !isYes(again) {
			fmt.Println("\n👋  Thanks for playing. Goodbye!")
			break
		}
		fmt.Println()
	}
}

func playGame(reader *bufio.Reader) {
	// TODO
}

func makeGuess(engine *Engine, reader *bufio.Reader, questionCount int) {
	// TODO
}

// ── Answer parsing ────────────────────────────────────────────────────────────

type answerType int

const (
	answerYes answerType = iota
	answerNo
	answerDontKnow
	answerUnknown
)
