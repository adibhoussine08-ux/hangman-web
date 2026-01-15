Jeu du Pendu 
Ce projet est une interface graphiqye  du jeu du pendu, développée en Go .
Le joueur peut jouer en solo (mot aléatoire selon la difficulté) ou en duo (mot choisi par un autre joueur).

Lancer le projet
go run main.go words.go score.go
go run .

Structure du projet
hangman/
│
├── main.go
├── words.go
├── score.go
│
├── templates/
│   ├── index.html
│   ├── setword.html
│   ├── game.html
│   ├── gameover.html
│   └── scores.html
│
├── static/
│   ├── css/style.css
│   └── img/hangman0.png → hangman7.png
│
└── README.md

Fonctionnalités
Mode Solo : mot aléatoire selon la difficulté

Mode Duo : un joueur choisit un mot

Difficultés : facile, moyen, difficile

Gestion des lettres 


Affichage du pendu selon les erreurs

Système de vies

Page de fin de partie (victoire/défaite)

Tableau des scores
