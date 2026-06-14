package main
import (
	"fmt"
	"os"
	"bufio"
	"slices"
	"math/rand"
	"time"
	str "strings"
	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)
func check(e error) {
    if e != nil {
        panic(e)
    }
}

const (
	COLOR_GRAY = iota
	COLOR_YELLOW
	COLOR_GREEN
)

const (
	GAME_RUNNING = iota
	GAME_LOSE
	GAME_WIN
)
type model struct {
	game_state int
	current_input string
	attempts []string
	attempts_colors [][]int
	valid_words []string
	right_word string
	keyboard [26]int
}

func (m model) Init() tea.Cmd {
    // Just return `nil`, which means "no I/O right now, please."
    return nil
}

func readLines(strings []string, filename string) []string {
	
	file, err := os.Open(filename)
	check(err)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		strings = append(strings, scanner.Text())
	}
	return strings
}
func initialModel() model {
	s := rand.NewSource(time.Now().Unix())
	r := rand.New(s)
	m := model{}
	answers := []string{}
	m.valid_words = readLines(m.valid_words, "wordle-words.txt")
	answers = readLines(answers, "wordle-answers.txt")
	
	m.right_word = str.ToUpper(answers[r.Intn(len(answers))])
	for i := range m.keyboard {
		m.keyboard[i] = -1
	}
	return m
}

func get_sum(nums []int) int {
	s := 0
	for _,v := range nums {
		s+=v
	}
	return s
}
func make_attempt(m *model) {
	word := str.Clone(m.right_word)
	
	m.attempts = append(m.attempts, m.current_input)

	colors := []int{0,0,0,0,0}
	for idx, ch := range m.current_input {
		found_idx := str.IndexRune(word, ch); 
		if found_idx!=-1 {
			if(found_idx == idx) {
				colors[idx] = COLOR_GREEN
			} else {
				colors[idx] = COLOR_YELLOW
			}
			word = str.Replace(word, string(ch), string('#'), 1)
		} else {
			colors[idx] = COLOR_GRAY
		}
		if(m.keyboard[ch-'A'] < colors[idx]) {
			m.keyboard[ch-'A'] = colors[idx]
		}
	}
	
	m.attempts_colors = append(m.attempts_colors, colors)
	if(get_sum(colors) == 10) {
		m.game_state = GAME_WIN
	} else {
		if(len(m.attempts) == 6) {
			m.game_state = GAME_LOSE
		}
	}
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {

    // Is it a key press?
    case tea.KeyPressMsg:

        // Cool, what was the actual key pressed?
        switch msg.String() {

        // These keys should exit the program.
        case "ctrl+c", "esc":
            return m, tea.Quit
		case "backspace":
			if(len(m.current_input) > 0) {
				m.current_input = m.current_input[:len(m.current_input)-1]
			}
        // The "enter" key and the space bar toggle the selected state
        // for the item that the cursor is pointing at.
        case "enter":
			if len(m.attempts) < 6 {
				if len(m.current_input) == 5 && slices.Contains(m.valid_words, str.ToLower(m.current_input)) {
					make_attempt(&m)
					m.current_input = ""
				}
			}
		case "f2":
			m = initialModel()
		default:

			if m.game_state == GAME_RUNNING &&
			len(m.current_input) < 5 && 
			len(msg.Text) == 1 &&
			((msg.Text[0] >= 'a' && msg.Text[0] <= 'z') || (msg.Text[0] >= 'A' && msg.Text[0] <= 'Z')) {
				m.current_input+= str.ToUpper(msg.Text)
			}
        }
    }

    // Return the updated model to the Bubble Tea runtime for processing.
    // Note that we're not returning a command.
    return m, nil
}
func (m model) View() tea.View {
	yellow := lip.NewStyle().Foreground(lip.BrightYellow).Bold(true)
	green := lip.NewStyle().Foreground(lip.BrightGreen).Bold(true)
	gray := lip.NewStyle().Foreground(lip.BrightBlack).Bold(true)
	white := lip.NewStyle().Foreground(lip.White)
	var styles = [3]lip.Style{gray, yellow, green}

	var s str.Builder
	for attempt_num, guess := range m.attempts {
		for idx, chr := range guess {
			s.WriteString(styles[m.attempts_colors[attempt_num][idx]].Render(string(chr)+ " "))
		}
		s.WriteByte('\n')
	}
    // The header
	for _, chr := range m.current_input {
		s.WriteString(string(chr)+" ")
	}
	for range 6-len(m.attempts) {
		s.WriteByte('\n')
	}
	s.WriteString("\n ")
	for _,c := range "QWERTYUIOP ASDFGHJKL ZXCVBNM" {
		if(c == ' ') {
			s.WriteString("\n ")
			continue
		}
		if(m.keyboard[c-'A'] != -1) {

			s.WriteString(styles[m.keyboard[c-'A']].Render(" "+string(c)))
		} else {
			s.WriteString(white.Render(" " +string(c)))
		}
	}
	s.WriteByte('\n')
	s.WriteByte('\n')
	switch m.game_state {
	case GAME_LOSE:

		s.WriteString("GAME OVER! ")
		fmt.Fprintf(&s, "Word: %s", m.right_word)
	case GAME_WIN:
		s.WriteString("You WON!")
	}
	s.WriteByte('\n')
	s.WriteByte('\n')
    // The footer
    s.WriteString("Press ESC to quit, F2 to restart.\n")
	v := tea.NewView(s.String())
	v.AltScreen = true
    // Send the UI for rendering
    return v
}
func main() {
    p := tea.NewProgram(initialModel())
    if _, err := p.Run(); err != nil {
        fmt.Printf("Alas, there's been an error: %v", err)
        os.Exit(1)
    }
}
