package main

import (
	"math/rand"
	"strings"
	"time"
)

type Quote struct {
	Text   string
	Author string
}

var quotes = []Quote{
	{Text: "The only limit to our realization of tomorrow is our doubts of today.", Author: "Franklin D. Roosevelt"},
	{Text: "Do not watch the clock; do what it does. Keep going.", Author: "Sam Levenson"},
	{Text: "Keep your face always toward the sunshine, and shadows will fall behind you.", Author: "Walt Whitman"},
	{Text: "The future belongs to those who believe in the beauty of their dreams.", Author: "Eleanor Roosevelt"},
	{Text: "Believe you can and you're halfway there.", Author: "Theodore Roosevelt"},
	{Text: "It is during our darkest moments that we must focus to see the light.", Author: "Aristotle"},
	{Text: "We may encounter many defeats but we must not be defeated.", Author: "Maya Angelou"},
	{Text: "Well begun is half done.", Author: "Aristotle"},
	{Text: "What lies behind us and what lies before us are tiny matters compared to what lies within us.", Author: "Ralph Waldo Emerson"},
	{Text: "The path to success is to take massive, focused action.", Author: "Tony Robbins"},
	{Text: "It always seems impossible until it is done.", Author: "Nelson Mandela"},
	{Text: "Success is not final, failure is not fatal: it is the courage to continue that counts.", Author: "Winston Churchill"},
	{Text: "Your time is limited, don't waste it living someone else's life.", Author: "Steve Jobs"},
	{Text: "Write code as if the next person who maintains it is a psychopath who knows where you live.", Author: "John Woods"},
	{Text: "Simplicity is the ultimate sophistication.", Author: "Leonardo da Vinci"},
	{Text: "The only way to do great work is to love what you do.", Author: "Steve Jobs"},
	{Text: "Talk is cheap. Show me the code.", Author: "Linus Torvalds"},
	{Text: "Programs must be written for people to read, and only incidentally for machines to execute.", Author: "Harold Abelson"},
	{Text: "Truth can only be found of one source: the source of nature.", Author: "Leonardo da Vinci"},
	{Text: "Strive not to be a success, but rather to be of value.", Author: "Albert Einstein"},
	{Text: "I have not failed. I've just found 10,000 ways that won't work.", Author: "Thomas Edison"},
	{Text: "Quality is not an act, it is a habit.", Author: "Aristotle"},
	{Text: "Be yourself; everyone else is already taken.", Author: "Oscar Wilde"},
	{Text: "Life is what happens when you're busy making other plans.", Author: "John Lennon"},
	{Text: "The best way to predict the future is to invent it.", Author: "Alan Kay"},
}

var words = []string{
	"the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog", "while", "evening",
	"sun", "slowly", "disappeared", "behind", "distant", "hills", "terminal", "typing",
	"developer", "keyboard", "package", "function", "variable", "interface", "struct",
	"channel", "goroutine", "pointer", "compiler", "runtime", "application", "database",
	"client", "server", "network", "protocol", "security", "encryption", "source", "binary",
	"algorithm", "complexity", "iteration", "recursion", "array", "slice", "string", "number",
	"boolean", "object", "class", "method", "module", "import", "export", "system", "process",
	"memory", "thread", "mutex", "lock", "concurrency", "parallel", "asynchronous", "synchronous",
	"event", "callback", "promise", "future", "stream", "buffer", "socket", "endpoint", "routing",
	"middleware", "request", "response", "header", "payload", "token", "session", "cookie",
	"query", "index", "schema", "migration", "transaction", "commit", "rollback", "cache",
	"proxy", "gateway", "balancer", "cluster", "node", "container", "image", "volume",
	"registry", "deployment", "service", "ingress", "pod", "config", "secret", "log", "metric",
	"trace", "span", "context", "deadline", "timeout", "cancel", "error", "panic", "recover",
}

var programmingSnippets = []string{
	"func main() {\n\tfmt.Println(\"Hello, World!\")\n}",
	"type User struct {\n\tID   int    `json:\"id\"`\n\tName string `json:\"name\"`\n}",
	"for i := 0; i < len(arr); i++ {\n\tsum += arr[i]\n}",
	"const greet = (name) => `Hello, ${name}!`;",
	"interface Model {\n\tUpdate(msg Msg) (Model, Cmd)\n\tView() string\n}",
	"def fibonacci(n):\n\treturn n if n <= 1 else fibonacci(n-1) + fibonacci(n-2)",
	"impl Programmer {\n\tfn drink_coffee(&mut self) {\n\t\tself.energy += 10;\n\t}\n}",
	"SELECT name, email FROM users WHERE active = true ORDER BY name ASC;",
	"if err != nil {\n\treturn fmt.Errorf(\"failed to load config: %w\", err)\n}",
	"ch := make(chan string)\ngo func() {\n\tch <- \"done\"\n}()\nmsg := <-ch",
}

var markovChain map[string][]string

func init() {
	rand.Seed(time.Now().UnixNano())
}

func initMarkov() {
	markovChain = make(map[string][]string)

	// Feed words list transitions
	for i := 0; i < len(words)-1; i++ {
		w1 := words[i]
		w2 := words[i+1]
		markovChain[w1] = append(markovChain[w1], w2)
	}

	// Feed quotes transitions
	for _, q := range quotes {
		feedText(q.Text)
	}
}

func feedText(text string) {
	w := strings.Fields(strings.ToLower(text))
	for i := 0; i < len(w)-1; i++ {
		// remove common punctuation to keep chains clean
		w1 := cleanWord(w[i])
		w2 := cleanWord(w[i+1])
		if w1 != "" && w2 != "" {
			markovChain[w1] = append(markovChain[w1], w2)
		}
	}
}

func cleanWord(word string) string {
	word = strings.Trim(word, ".,;:!?\"'()[]{}")
	return word
}

func GenerateMarkovText(length int) string {
	if len(markovChain) == 0 {
		initMarkov()
	}

	keys := make([]string, 0, len(markovChain))
	for k := range markovChain {
		keys = append(keys, k)
	}

	if len(keys) == 0 {
		return "This is fallback text if markov fails."
	}

	current := keys[rand.Intn(len(keys))]
	result := []string{strings.Title(current)}

	for i := 1; i < length; i++ {
		choices := markovChain[current]
		if len(choices) == 0 {
			current = keys[rand.Intn(len(keys))]
		} else {
			current = choices[rand.Intn(len(choices))]
		}
		result = append(result, current)
	}

	return strings.Join(result, " ") + "."
}

func GetRandomQuote() Quote {
	return quotes[rand.Intn(len(quotes))]
}

func GetRandomWords(count int) string {
	var result string
	for i := 0; i < count; i++ {
		if i > 0 {
			result += " "
		}
		result += words[rand.Intn(len(words))]
	}
	return result
}

func GetRandomProgramming() string {
	return programmingSnippets[rand.Intn(len(programmingSnippets))]
}
