package main

import (
    "errors"
    "math/rand"
)

var easyWords = []string{
    "CHAT", "MAISON", "ARBRE", "SOLEIL", "LIVRE", "VOITURE",
    "PORTE", "MER", "LUNE", "NEZ", "MAIN", "PIED", "POMME", "ROUE",
}

var mediumWords = []string{
    "ORDINATEUR", "PROGRAMME", "PENDU", "GOLANG", "CARNET",
    "JARDIN", "BONHEUR", "MYSTERE", "FENETRE", "TABLETTE",
}

var hardWords = []string{
    "XYLOPHONE", "PSYCHOLOGIE", "HYPOTHESE", "KIOSQUE",
    "EXTRAORDINAIRE", "PARADOXAL", "SYMPHONIE", "ASTROPHYSIQUE",
}

func GetRandomWord(difficulty string) (string, error) {
    var list []string
    switch difficulty {
    case "easy":
        list = easyWords
    case "hard":
        list = hardWords
    default:
        list = mediumWords
    }

    if len(list) == 0 {
        return "", errors.New("no words available")
    }

    return list[rand.Intn(len(list))], nil
}
