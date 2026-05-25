# syntax=docker/dockerfile:1.3

FROM alpine:3.23.3 as final


RUN addgroup -g 100101 -S sudokugroup && \
    adduser -u 100100 -S -G sudokugroup sudokuuser

WORKDIR /sudoku-app
COPY --chown=sudokuuser:sudokugroup ./sudoku-solver /sudoku-app
COPY --chown=sudokuuser:sudokugroup ./puzzles /sudoku-app

USER sudokuuser

CMD ./sudoku-solver puzzles/hardest.txt