package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var (
		questionsFile = flag.String("file", "questions.json", "Path to questions JSON file")
		shuffle       = flag.Bool("shuffle", true, "Shuffle questions order")
		limit         = flag.Int("limit", 0, "Limit number of questions (0 = all)")
		category      = flag.String("category", "", "Filter by category")
		difficulty    = flag.String("difficulty", "", "Filter by difficulty (easy, medium, hard)")
		help          = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = showUsage
	flag.Parse()

	if *help {
		showUsage()
		return
	}

	// Load questions
	quiz, err := loadQuestions(*questionsFile)
	if err != nil {
		fmt.Printf("Error loading questions: %v\n", err)
		
		// Offer to create sample file if default file doesn't exist
		if *questionsFile == "questions.json" {
			fmt.Println("\nWould you like to create a sample questions file? (y/n): ")
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) == "y" || strings.ToLower(response) == "yes" {
				if err := createSampleQuestions("questions.json"); err != nil {
					fmt.Printf("Error creating sample file: %v\n", err)
					os.Exit(1)
				}
				fmt.Println("Sample questions.json created! Run the quiz again.")
				return
			}
		}
		os.Exit(1)
	}

	if len(quiz.Questions) == 0 {
		fmt.Println("No questions found in the file.")
		os.Exit(1)
	}

	// Filter questions
	filteredQuestions := filterQuestions(quiz.Questions, *category, *difficulty)
	if len(filteredQuestions) == 0 {
		fmt.Println("No questions match the specified filters.")
		os.Exit(1)
	}

	// Apply limit
	if *limit > 0 && *limit < len(filteredQuestions) {
		filteredQuestions = filteredQuestions[:*limit]
	}

	// Create quiz session
	session := &QuizSession{
		Questions: filteredQuestions,
	}

	// Shuffle if requested
	if *shuffle {
		session.shuffleQuestions()
	}

	// Show quiz info
	fmt.Println("=== CLI QUIZ GAME ===")
	fmt.Printf("Questions loaded: %d\n", len(session.Questions))
	if *category != "" {
		fmt.Printf("Category filter: %s\n", *category)
	}
	if *difficulty != "" {
		fmt.Printf("Difficulty filter: %s\n", *difficulty)
	}
	if *shuffle {
		fmt.Println("Questions will be shuffled")
	}
	
	fmt.Print("\nReady to start? Press Enter...")
	fmt.Scanln()

	// Run the quiz
	session.runQuiz()
	
	// Show results
	session.showResults()
}

func filterQuestions(questions []Question, category, difficulty string) []Question {
	var filtered []Question
	
	for _, q := range questions {
		// Filter by category
		if category != "" && !strings.EqualFold(q.Category, category) {
			continue
		}
		
		// Filter by difficulty
		if difficulty != "" && !strings.EqualFold(q.Difficulty, difficulty) {
			continue
		}
		
		filtered = append(filtered, q)
	}
	
	return filtered
}

func createSampleQuestions(filename string) error {
	sampleQuiz := Quiz{
		Questions: []Question{
			{
				ID:         1,
				Type:       MultipleChoice,
				Question:   "What is the capital of France?",
				Options:    []string{"London", "Berlin", "Paris", "Madrid"},
				Answer:     3.0,
				Category:   "Geography",
				Difficulty: "easy",
			},
			{
				ID:         2,
				Type:       TrueFalse,
				Question:   "The Earth is flat.",
				Answer:     false,
				Category:   "Science",
				Difficulty: "easy",
			},
			{
				ID:         3,
				Type:       MultipleChoice,
				Question:   "Which programming language is known for its simplicity and readability?",
				Options:    []string{"C++", "Python", "Assembly", "Perl"},
				Answer:     2.0,
				Category:   "Programming",
				Difficulty: "easy",
			},
			{
				ID:         4,
				Type:       MultipleChoice,
				Question:   "What is the largest planet in our solar system?",
				Options:    []string{"Earth", "Mars", "Jupiter", "Saturn"},
				Answer:     3.0,
				Category:   "Science",
				Difficulty: "medium",
			},
			{
				ID:         5,
				Type:       TrueFalse,
				Question:   "Go was created by Google.",
				Answer:     true,
				Category:   "Programming",
				Difficulty: "medium",
			},
			{
				ID:         6,
				Type:       MultipleChoice,
				Question:   "Which year was the first iPhone released?",
				Options:    []string{"2005", "2006", "2007", "2008"},
				Answer:     3.0,
				Category:   "Technology",
				Difficulty: "medium",
			},
			{
				ID:         7,
				Type:       MultipleChoice,
				Question:   "What is the time complexity of binary search?",
				Options:    []string{"O(n)", "O(log n)", "O(n²)", "O(1)"},
				Answer:     2.0,
				Category:   "Programming",
				Difficulty: "hard",
			},
			{
				ID:         8,
				Type:       TrueFalse,
				Question:   "Mount Everest is the tallest mountain on Earth.",
				Answer:     true,
				Category:   "Geography",
				Difficulty: "easy",
			},
		},
	}

	data, err := json.MarshalIndent(sampleQuiz, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func showUsage() {
	fmt.Println("CLI Quiz Game - Interactive command-line quiz application")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  quiz [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -file string       Path to questions JSON file (default: questions.json)")
	fmt.Println("  -shuffle           Shuffle questions order (default: true)")
	fmt.Println("  -limit int         Limit number of questions (default: 0 = all)")
	fmt.Println("  -category string   Filter by category")
	fmt.Println("  -difficulty string Filter by difficulty (easy, medium, hard)")
	fmt.Println("  -help              Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  quiz                                    # Run quiz with default settings")
	fmt.Println("  quiz -file myquiz.json                  # Use custom questions file")
	fmt.Println("  quiz -category Programming              # Only programming questions")
	fmt.Println("  quiz -difficulty easy -limit 5          # 5 easy questions only")
	fmt.Println("  quiz -category Science -shuffle=false   # Science questions in order")
	fmt.Println()
	fmt.Println("Question File Format (JSON):")
	fmt.Println(`  {
    "questions": [
      {
        "id": 1,
        "type": "multiple",
        "question": "What is 2+2?",
        "options": ["3", "4", "5", "6"],
        "answer": 2,
        "category": "Math",
        "difficulty": "easy"
      },
      {
        "id": 2,
        "type": "truefalse",
        "question": "The sky is blue.",
        "answer": true,
        "category": "General",
        "difficulty": "easy"
      }
    ]
  }`)
}