package main

import (
    "encoding/csv"
    "os"
    "strconv"
    "time"
)

const scoreFile = "scores.txt"

type Score struct {
    Player     string
    Mode       string
    Difficulty string
    Word       string
    Won        bool
    Errors     int
    Duration   int
    Date       time.Time
}

func SaveScoreFromGame(g *Game) {
    if g == nil || g.Mode != ModeSolo {
        return
    }

    duration := g.EndTime.Sub(g.StartTime)
    sec := int(duration.Seconds())
    if sec < 0 {
        sec = 0
    }

    s := Score{
        Player:     g.Player,
        Mode:       string(g.Mode),
        Difficulty: string(g.Difficulty),
        Word:       g.TargetWord,
        Won:        g.IsWin,
        Errors:     g.WrongGuesses,
        Duration:   sec,
        Date:       time.Now(),
    }

    file, err := os.OpenFile(scoreFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil {
        return
    }
    defer file.Close()

    writer := csv.NewWriter(file)
    defer writer.Flush()

    record := []string{
        s.Player,
        s.Mode,
        s.Difficulty,
        s.Word,
        strconv.FormatBool(s.Won),
        strconv.Itoa(s.Errors),
        strconv.Itoa(s.Duration),
        s.Date.Format(time.RFC3339),
    }

    writer.Write(record)
}

func LoadScores() ([]Score, error) {
    _, err := os.Stat(scoreFile)
    if os.IsNotExist(err) {
        return []Score{}, nil
    }

    file, err := os.Open(scoreFile)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    r := csv.NewReader(file)
    rows, err := r.ReadAll()
    if err != nil {
        return nil, err
    }

    scores := []Score{}
    for _, row := range rows {
        if len(row) < 8 {
            continue
        }
        won, _ := strconv.ParseBool(row[4])
        errorsCount, _ := strconv.Atoi(row[5])
        duration, _ := strconv.Atoi(row[6])
        date, _ := time.Parse(time.RFC3339, row[7])

        s := Score{
            Player:     row[0],
            Mode:       row[1],
            Difficulty: row[2],
            Word:       row[3],
            Won:        won,
            Errors:     errorsCount,
            Duration:   duration,
            Date:       date,
        }
        scores = append(scores, s)
    }

    return scores, nil
}
