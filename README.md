# Sudoku Solver App

Sudoku Solver App is a golang application for solving sudoku puzzles from images and text form.

Input data formats:
- Text: Peter Norvig's notation: a string of characters with 1-9 indicating a digit, and a 0 or period specifying an empty square. All other characters are ignored (including spaces, newlines, dashes, and bars).
Examples:
```text
"4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......"

`
400000805
030000000
000700000
020000060
000080400
000010000
000603070
500200000
104000000`

`
4 . . |. . . |8 . 5 
. 3 . |. . . |. . . 
. . . |7 . . |. . . 
------+------+------
. 2 . |. . . |. 6 . 
. . . |. 8 . |4 . . 
. . . |. 1 . |. . . 
------+------+------
. . . |6 . 3 |. 7 . 
5 . . |2 . . |. . . 
1 . 4 |. . . |. . . 
`
```
- Images: b/w image with clear visible sudoku grid, see examples in ./images. Supported formats: .jpeg, .png, .webp.

## How to use
- Firstly, you need to build a docker image for the app:
```bash
make image
```
- After that you can use the image to solve puzzles in CLI mode:
```bash
docker run -it --rm -v ./puzzles:/sudoku-app/puzzles sudoku-solver:final ./sudoku-solver ./puzzles/hardest.txt
...
. . .│. 7 .│. 2 .    5 9 4│8 7 6│1 2 3
8 . .│. . .│. . 6    8 2 3│9 1 4│7 5 6
. 1 .│2 . 5│. . .    6 1 7│2 3 5│8 9 4
─────┼─────┼─────    ─────┼─────┼─────
9 . 5│4 . .│. . 8    9 6 5│4 2 1│3 7 8
. . .│. . .│. . .    7 8 1│6 5 3│9 4 2
3 . .│. . 8│5 . 1    3 4 2│7 9 8│5 6 1
─────┼─────┼─────    ─────┼─────┼─────
. . .│3 . 2│. 8 .    1 5 9│3 4 2│6 8 7
4 . .│. . .│. . 9    4 3 6│5 8 7│2 1 9
. 7 .│. 6 .│. . .    2 7 8│1 6 9│4 3 5
    
./puzzles/hardest.txt solved 10 of 10
```
Solve a puzzle from an image (image directory must belong to group 100101 so container can write an answer image):
```bash
sudo chgr 100101 images

docker run -it --rm -v ./images:/sudoku-app/images sudoku-solver:final ./sudoku-solver ./images/black.png
```

### Telegram bot
Bot accepts an image of a sudoku puzzle and answers with a solution image.

-  Generate self-signed certificate (skip if you already have a certificate)
```bash
mkdir dev/certs
sudo ./dev/gen_cert.sh dev/certs $YOUR_DOMAIN_NAME
```
- Fill prod.env with environment properties (bot token, webhook url, path to certificate and key):
```text
SUDOKU_SOLVER_TOKEN=<YOUR TOKEN FROM BOT FATHER>
SUDOKU_SOLVER_WEBHOOKURL=https://$YOUR_DOMAIN_NAME:8443
SUDOKU_SOLVER_CERTPATH=./certs/sudoku-solver.pem
SUDOKU_SOLVER_KEYPATH=./certs/sudoku-solver.key
``` 
You can use _template.env_ as an example.
- Run the container
```bash
docker compose up -d
...
docker compose down
```

## Development
- Make image with opencv and golang environment:
```bash
make image-dev
```
- Run dev-container and attach vs-code to it:
```bash
make dev
```

## TODO
- Optimize solver.go (use arrays instead of maps, approx 10x faster)

## References
1. [Solving Every Sudoku Puzzle](https://norvig.com/sudoku.html)
2. [Решалка судоку: сам не представляю, как она у меня получилась](https://habr.com/ru/companies/timeweb/articles/903580/)