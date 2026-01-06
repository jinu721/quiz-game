package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type QuestionType string

const (
	MultipleChoice QuestionType = "multiple"
	TrueFalse      QuestionType = "truefalse"
)

type Question struct {
	ID       int          `json:"id"`
	Type     QuestionType `json:"type"`
	Question string       `json:"question"`
	Options  []string     `json:"options,omitempty"`
	Answer   interface{}  `json:"answer"`
	Category string       `json:"category"`
	Difficulty string     `json:"difficulty"`
}

type QuizResult struct {
	Question       Question
	UserAnswer     interface{}
	CorrectAnswer  interface{}
	IsCorrect      bool
	TimeTaken      time.Duration
}

type QuizSession struct {
	Questions    []Question
	Results      []QuizResult
	StartTime    time.Time
	TotalTime    time.Duration
	Score        int
	MaxScore     int
}

type Quiz struct {
	Questions []Question `json:"questions"`
}

func loadQuestions(filename string) (*Quiz, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read questions file: %v", err)
	}

	var quiz Quiz
	if err := json.Unmarshal(data, &quiz); err != nil {
		return nil, fmt.Errorf("failed to parse questions: %v", err)
	}

	return &quiz, nil
}

func (qs *QuizSession) shuffleQuestions() {
	rand.Seed(time.Now().UnixNano())
	for i := range qs.Questions {
		j := rand.Intn(i + 1)
		qs.Questions[i], qs.Questions[j] = qs.Questions[j], qs.Questions[i]
	}
}

func (qs *QuizSession) askQuestion(q Question) QuizResult {
	startTime := time.Now()
	
	fmt.Printf("\n--- Question %d ---\n", len(qs.Results)+1)
	fmt.Printf("Category: %s | Difficulty: %s\n", q.Category, q.Difficulty)
	fmt.Printf("\n%s\n\n", q.Question)

	var userAnswer interface{}
	
	switch q.Type {
	case MultipleChoice:
		for i, option := range q.Options {
			fmt.Printf("%d. %s\n", i+1, option)
		}
		fmt.Print("\nYour answer (1-", len(q.Options), "): ")
		
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		
		if choice, err := strconv.Atoi(input); err == nil && choice >= 1 && choice <= len(q.Options) {
			userAnswer = choice
		} else {
			fmt.Println("Invalid input. Marking as incorrect.")
			userAnswer = -1
		}

	case TrueFalse:
		fmt.Println("1. True")
		fmt.Println("2. False")
		fmt.Print("\nYour answer (1 for True, 2 for False): ")
		
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		
		switch input {
		case "1", "true", "True", "TRUE", "t", "T":
			userAnswer = true
		case "2", "false", "False", "FALSE", "f", "F":
			userAnswer = false
		default:
			fmt.Println("Invalid input. Marking as incorrect.")
			userAnswer = nil
		}
	}

	timeTaken := time.Since(startTime)
	isCorrect := qs.checkAnswer(q, userAnswer)
	
	if isCorrect {
		fmt.Println("✓ Correct!")
		qs.Score++
	} else {
		fmt.Printf("✗ Incorrect. The correct answer was: %v\n", qs.formatAnswer(q, q.Answer))
	}
	
	fmt.Printf("Time taken: %.1f seconds\n", timeTaken.Seconds())

	return QuizResult{
		Question:      q,
		UserAnswer:    userAnswer,
		CorrectAnswer: q.Answer,
		IsCorrect:     isCorrect,
		TimeTaken:     timeTaken,
	}
}

func (qs *QuizSession) checkAnswer(q Question, userAnswer interface{}) bool {
	switch q.Type {
	case MultipleChoice:
		if userChoice, ok := userAnswer.(int); ok {
			if correctChoice, ok := q.Answer.(float64); ok {
				return userChoice == int(correctChoice)
			}
		}
	case TrueFalse:
		if userBool, ok := userAnswer.(bool); ok {
			if correctBool, ok := q.Answer.(bool); ok {
				return userBool == correctBool
			}
		}
	}
	return false
}

func (qs *QuizSession) formatAnswer(q Question, answer interface{}) string {
	switch q.Type {
	case MultipleChoice:
		if choice, ok := answer.(float64); ok {
			choiceInt := int(choice)
			if choiceInt >= 1 && choiceInt <= len(q.Options) {
				return fmt.Sprintf("%d. %s", choiceInt, q.Options[choiceInt-1])
			}
		}
	case TrueFalse:
		if b, ok := answer.(bool); ok {
			if b {
				return "True"
			}
			return "False"
		}
	}
	return fmt.Sprintf("%v", answer)
}

func (qs *QuizSession) runQuiz() {
	qs.StartTime = time.Now()
	qs.MaxScore = len(qs.Questions)
	
	fmt.Println("=== QUIZ STARTED ===")
	fmt.Printf("Total Questions: %d\n", len(qs.Questions))
	fmt.Println("Press Enter after each answer...")
	
	for _, question := range qs.Questions {
		result := qs.askQuestion(question)
		qs.Results = append(qs.Results, result)
		
		// Show progress
		fmt.Printf("\nProgress: %d/%d questions completed\n", len(qs.Results), len(qs.Questions))
		
		if len(qs.Results) < len(qs.Questions) {
			fmt.Print("Press Enter to continue...")
			bufio.NewScanner(os.Stdin).Scan()
		}
	}
	
	qs.TotalTime = time.Since(qs.StartTime)
}

func (qs *QuizSession) showResults() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("                QUIZ RESULTS")
	fmt.Println(strings.Repeat("=", 50))
	
	// Overall score
	percentage := float64(qs.Score) / float64(qs.MaxScore) * 100
	fmt.Printf("Final Score: %d/%d (%.1f%%)\n", qs.Score, qs.MaxScore, percentage)
	fmt.Printf("Total Time: %.1f seconds\n", qs.TotalTime.Seconds())
	fmt.Printf("Average Time per Question: %.1f seconds\n", qs.TotalTime.Seconds()/float64(len(qs.Questions)))
	
	// Performance rating
	var rating string
	switch {
	case percentage >= 90:
		rating = "Excellent! 🌟"
	case percentage >= 80:
		rating = "Great job! 👍"
	case percentage >= 70:
		rating = "Good work! 👌"
	case percentage >= 60:
		rating = "Not bad! 🙂"
	default:
		rating = "Keep practicing! 📚"
	}
	fmt.Printf("Performance: %s\n\n", rating)
	
	// Category breakdown
	categoryStats := make(map[string]struct{ correct, total int })
	for _, result := range qs.Results {
		stats := categoryStats[result.Question.Category]
		stats.total++
		if result.IsCorrect {
			stats.correct++
		}
		categoryStats[result.Question.Category] = stats
	}
	
	fmt.Println("Performance by Category:")
	for category, stats := range categoryStats {
		catPercentage := float64(stats.correct) / float64(stats.total) * 100
		fmt.Printf("  %-15s: %d/%d (%.1f%%)\n", category, stats.correct, stats.total, catPercentage)
	}
	
	// Detailed results
	fmt.Println("\nDetailed Results:")
	for i, result := range qs.Results {
		status := "✗"
		if result.IsCorrect {
			status = "✓"
		}
		fmt.Printf("%2d. %s [%s] %s (%.1fs)\n", 
			i+1, status, result.Question.Category, 
			result.Question.Question[:min(50, len(result.Question.Question))], 
			result.TimeTaken.Seconds())
		
		if !result.IsCorrect {
			fmt.Printf("    Your answer: %v | Correct: %v\n", 
				qs.formatUserAnswer(result), 
				qs.formatAnswer(result.Question, result.CorrectAnswer))
		}
	}
}

func (qs *QuizSession) formatUserAnswer(result QuizResult) string {
	switch result.Question.Type {
	case MultipleChoice:
		if choice, ok := result.UserAnswer.(int); ok && choice >= 1 && choice <= len(result.Question.Options) {
			return fmt.Sprintf("%d. %s", choice, result.Question.Options[choice-1])
		}
		return "Invalid"
	case TrueFalse:
		if b, ok := result.UserAnswer.(bool); ok {
			if b {
				return "True"
			}
			return "False"
		}
		return "Invalid"
	}
	return fmt.Sprintf("%v", result.UserAnswer)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}