package main

import (
    "fmt"
    "html/template"
    "math/rand"
    "net/http"
    "regexp"
    "strings"
    "time"
)

type Mode string
type Difficulty string

const (
    ModeSolo Mode = "solo"
    ModeDuo  Mode = "duo"

    DiffEasy   Difficulty = "easy"
    DiffMedium Difficulty = "medium"
    DiffHard   Difficulty = "hard"
)

type Game struct {
    Mode       Mode
    Difficulty Difficulty

    Player string

    
    Player1 string
    Player2 string
    Writer  string
    Guesser string

    TargetWord   string
    HiddenWord   string
    LettersTried []string
    WrongGuesses int
    Lives        int

    IsOver bool
    IsWin  bool

    LastMessage      string
    LastGuessCorrect bool
    LastGuessAttempt string

    StartTime time.Time
    EndTime   time.Time
}

var (
    currentGame *Game

    tplIndex    = "templates/index.html"
    tplSetWord  = "templates/setword.html"
    tplGame     = "templates/game.html"
    tplGameOver = "templates/gameover.html"
    tplScores   = "templates/scores.html"
)

func main() {
    rand.Seed(time.Now().UnixNano())

    mux := http.NewServeMux()

    // fichiers statiques
    fs := http.FileServer(http.Dir("static"))
    mux.Handle("/static/", http.StripPrefix("/static/", fs))

    // routes
    mux.HandleFunc("/", indexHandler)
    mux.HandleFunc("/start", startHandler)
    mux.HandleFunc("/setword", setWordHandler)
    mux.HandleFunc("/play", playHandler)
    mux.HandleFunc("/game", gameHandler)
    mux.HandleFunc("/guess", guessHandler)
    mux.HandleFunc("/gameover", gameOverHandler)
    mux.HandleFunc("/scores", scoresHandler)

    fmt.Println("Serveur lancé sur http://localhost:8080")
    http.ListenAndServe(":8080", mux)
}

// Page d'acceuik avec un pseudo et un mode plus difficulté
func indexHandler(w http.ResponseWriter, r *http.Request) {
    
    if currentGame != nil && !currentGame.IsOver && currentGame.TargetWord != "" {
        http.Redirect(w, r, "/game", http.StatusSeeOther)
        return
    }

    tmpl := template.Must(template.ParseFiles(tplIndex))
    tmpl.Execute(w, nil)
}

//  initialise la partie
func startHandler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "Erreur formulaire", http.StatusBadRequest)
        return
    }

    modeStr := r.FormValue("mode")
    diffStr := r.FormValue("difficulty")
    pseudo := strings.TrimSpace(r.FormValue("pseudo"))
    pseudo2 := strings.TrimSpace(r.FormValue("pseudo2"))

    if pseudo == "" {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    var mode Mode
    if modeStr == "duo" {
        mode = ModeDuo
    } else {
        mode = ModeSolo
    }

    var diff Difficulty
    switch diffStr {
    case "easy":
        diff = DiffEasy
    case "hard":
        diff = DiffHard
    default:
        diff = DiffMedium
    }

    if mode == ModeSolo {
        word, err := GetRandomWord(string(diff))
        if err != nil {
            http.Error(w, "Impossible de choisir un mot", http.StatusInternalServerError)
            return
        }

        target := strings.ToUpper(word)

        currentGame = &Game{
            Mode:       mode,
            Difficulty: diff,
            Player:     pseudo,
            TargetWord: target,
            HiddenWord: strings.Repeat("_", len([]rune(target))),
            Lives:      8,
            StartTime:  time.Now(),
            LettersTried: []string{},
        }

        http.Redirect(w, r, "/game", http.StatusSeeOther)
        return
    }

    // mode duo
    if pseudo2 == "" {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    writer := pseudo
    guesser := pseudo2
    if rand.Intn(2) == 1 {
        writer, guesser = guesser, writer
    }

    currentGame = &Game{
        Mode:       mode,
        Difficulty: diff,
        Player1:    pseudo,
        Player2:    pseudo2,
        Writer:     writer,
        Guesser:    guesser,
        Lives:      8,
    }

    http.Redirect(w, r, "/setword", http.StatusSeeOther)
}

func setWordHandler(w http.ResponseWriter, r *http.Request) {
    if currentGame == nil || currentGame.Mode != ModeDuo {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    if currentGame.TargetWord != "" {
        http.Redirect(w, r, "/game", http.StatusSeeOther)
        return
    }

    tmpl := template.Must(template.ParseFiles(tplSetWord))
    tmpl.Execute(w, currentGame)
}

//  enregistre le mo en duo
func playHandler(w http.ResponseWriter, r *http.Request) {
    if currentGame == nil || currentGame.Mode != ModeDuo {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    if err := r.ParseForm(); err != nil {
        http.Error(w, "Erreur formulaire", http.StatusBadRequest)
        return
    }

    target := strings.ToUpper(strings.TrimSpace(r.FormValue("target")))
    if target == "" || !isLettersOnly(target) {
        http.Redirect(w, r, "/setword", http.StatusSeeOther)
        return
    }

    currentGame.TargetWord = target
    currentGame.HiddenWord = strings.Repeat("_", len([]rune(target)))
    currentGame.LettersTried = []string{}
    currentGame.WrongGuesses = 0
    currentGame.Lives = 8
    currentGame.IsOver = false
    currentGame.IsWin = false
    currentGame.StartTime = time.Now()

    http.Redirect(w, r, "/game", http.StatusSeeOther)
}

// page de jeu
func gameHandler(w http.ResponseWriter, r *http.Request) {
    if currentGame == nil || currentGame.TargetWord == "" {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    tmpl := template.Must(template.ParseFiles(tplGame))
    tmpl.Execute(w, currentGame)
}

func guessHandler(w http.ResponseWriter, r *http.Request) {
    if currentGame == nil || currentGame.TargetWord == "" {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }
    if currentGame.IsOver {
        http.Redirect(w, r, "/gameover", http.StatusSeeOther)
        return
    }

    if err := r.ParseForm(); err != nil {
        http.Error(w, "Erreur formulaire", http.StatusBadRequest)
        return
    }

    guess := strings.ToUpper(strings.TrimSpace(r.FormValue("guess")))
    if guess == "" {
        http.Redirect(w, r, "/game", http.StatusSeeOther)
        return
    }

    if !isLettersOnly(guess) {
        currentGame.LastMessage = "Veuillez entrer uniquement des lettres."
        currentGame.LastGuessCorrect = false
        currentGame.LastGuessAttempt = guess
        http.Redirect(w, r, "/game", http.StatusSeeOther)
        return
    }

    currentGame.LastGuessAttempt = guess

    
    if len([]rune(guess)) > 1 {
        if guess == currentGame.TargetWord {
            currentGame.HiddenWord = currentGame.TargetWord
            currentGame.IsWin = true
            currentGame.IsOver = true
            currentGame.LastMessage = "Bravo ! Vous avez trouvé le mot."
            currentGame.LastGuessCorrect = true
        } else {
            currentGame.WrongGuesses += 2
            currentGame.Lives -= 2
            currentGame.LastMessage = "Ce mot n'est pas correct (-2 vies)."
            currentGame.LastGuessCorrect = false
        }
    } else {
        // lettre seulement
        already := false
        for _, l := range currentGame.LettersTried {
            if l == guess {
                already = true
                break
            }
        }
        if !already {
            currentGame.LettersTried = append(currentGame.LettersTried, guess)
        }

        found := false
        hiddenRunes := []rune(currentGame.HiddenWord)
        targetRunes := []rune(currentGame.TargetWord)

        for i, c := range targetRunes {
            if strings.ToUpper(string(c)) == guess {
                hiddenRunes[i] = c
                found = true
            }
        }

        currentGame.HiddenWord = string(hiddenRunes)

        if found {
            currentGame.LastMessage = "Bonne lettre !"
            currentGame.LastGuessCorrect = true
        } else {
            currentGame.WrongGuesses++
            currentGame.Lives--
            currentGame.LastMessage = "Mauvaise lettre (-1 vie)."
            currentGame.LastGuessCorrect = false
        }
    }

    // fin 
    if currentGame.HiddenWord == currentGame.TargetWord {
        currentGame.IsWin = true
        currentGame.IsOver = true
    }
    if currentGame.Lives <= 0 {
        currentGame.IsWin = false
        currentGame.IsOver = true
    }

    if currentGame.IsOver {
        currentGame.EndTime = time.Now()
        
        SaveScoreFromGame(currentGame)
        http.Redirect(w, r, "/gameover", http.StatusSeeOther)
        return
    }

    http.Redirect(w, r, "/game", http.StatusSeeOther)
}

// fin de partie
func gameOverHandler(w http.ResponseWriter, r *http.Request) {
    if currentGame == nil || !currentGame.IsOver {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    type ViewData struct {
        Game              *Game
        FinalMessage      string
        FormattedDuration string
    }

    duration := currentGame.EndTime.Sub(currentGame.StartTime)
    sec := int(duration.Seconds())
    if sec < 0 {
        sec = 0
    }

    msg := GetRandomEndMessage(currentGame.IsWin)

    data := ViewData{
        Game:              currentGame,
        FinalMessage:      msg,
        FormattedDuration: fmt.Sprintf("%d sec", sec),
    }

    tmpl := template.Must(template.ParseFiles(tplGameOver))
    tmpl.Execute(w, data)
}

func scoresHandler(w http.ResponseWriter, r *http.Request) {
    scores, err := LoadScores()
    if err != nil {
        http.Error(w, "Erreur de lecture des scores", http.StatusInternalServerError)
        return
    }

    tmpl := template.Must(template.ParseFiles(tplScores))
    tmpl.Execute(w, scores)
}


func isLettersOnly(s string) bool {
    re := regexp.MustCompile(`^[A-Za-zÀ-ÖØ-öø-ÿ]+$`)
    return re.MatchString(s)
}

func GetRandomEndMessage(win bool) string {
    if win {
        msgs := []string{
            "Victoire éclatante !",
            "Bien joué, tu as sauvé le pendu !",
            "Tu maîtrises l'art du mot caché.",
            "Impressionnant, tu as trouvé le mot !",
        }
        return msgs[rand.Intn(len(msgs))]
    }
    msgs := []string{
        "Dommage, le pendu n'a pas survécu…",
        "Perdu, mais tu peux toujours retenter ta chance.",
        "Le mot t'a échappé cette fois.",
        "La prochaine sera la bonne.",
    }
    return msgs[rand.Intn(len(msgs))]
}
