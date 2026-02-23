package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

type Input struct {
	Opponent string   `json:"opponent"`
	History  []string `json:"history"`
}

// Allowed moves permitted
var moves = []string{"rock", "paper", "scissors"}

// Define counter plays
func counter(move string) string {
	switch move {
	case "rock":
		return "paper"
	case "paper":
		return "scissors"
	case "scissors":
		return "rock"
	default:
		return moves[rand.Intn(3)]
	}
}

func randomMove() string {
	return moves[rand.Intn(3)]
}

func detectCycle(history []string) (string, bool) {
	if len(history) < 3 {
		return "", false
	}

	n := len(history)
	a := history[n-3]
	b := history[n-2]
	c := history[n-1]

	// Detect simple 3-cycle pattern
	if a != b && b != c && a != c {
		return counter(a), true
	}

	return "", false
}

func frequencyPredict(history []string) string {
	counts := map[string]int{
		"rock":     0,
		"paper":    0,
		"scissors": 0,
	}

	for _, move := range history {
		counts[move]++
	}

	maxMove := "rock"
	for move, count := range counts {
		if count > counts[maxMove] {
			maxMove = move
		}
	}

	return counter(maxMove)
}

func transitionPredict(history []string) (string, bool) {
	if len(history) < 2 {
		return "", false
	}

	transitions := map[string]map[string]int{
		"rock":     {"rock": 0, "paper": 0, "scissors": 0},
		"paper":    {"rock": 0, "paper": 0, "scissors": 0},
		"scissors": {"rock": 0, "paper": 0, "scissors": 0},
	}

	for i := 0; i < len(history)-1; i++ {
		transitions[history[i]][history[i+1]]++
	}

	last := history[len(history)-1]
	nextCounts := transitions[last]

	// Initialize best move and count
	bestMove := "rock"
	bestCount := 0

	for move, count := range nextCounts {
		if count > bestCount {
			bestMove = move
			bestCount = count
		}
	}

	if bestCount == 0 {
		return "", false
	}

	return counter(bestMove), true
}

func main() {
	// Collect input from command line
	var input Input
	err := json.NewDecoder(os.Stdin).Decode(&input)
	if err != nil {
		fmt.Print(randomMove())
		return
	}

	history := input.History

	// Play a random move if history is absent
	if len(history) == 0 {
		fmt.Print(randomMove())
		return
	}

	// Detect repetitive plays
	last := history[len(history)-1]
	repeatCount := 0
	for i := len(history) - 1; i >= 0; i-- {
		if history[i] == last {
			repeatCount++
		} else {
			break
		}
	}

	if repeatCount >= 3 {
		fmt.Print(counter(last))
		return
	}

	// Identify cycle plays
	if move, ok := detectCycle(history); ok {
		fmt.Print(move)
		return
	}

	// Counter transition moves with 1st Markov pattern
	if move, ok := transitionPredict(history); ok {
		fmt.Print(move)
		return
	}

	// If all else fails, counter highest occuring play
	fmt.Print(frequencyPredict(history))
}
