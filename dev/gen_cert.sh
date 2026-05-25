#!/bin/bash
openssl req -newkey rsa:2048 -sha256 -nodes -keyout $1/sudoku-solver.key -x509 -days 365 -out $1/sudoku-solver.pem -subj "/C=US/ST=New York/L=Brooklyn/O=Example Brooklyn Company/CN=$2"
chown :100101 $1/sudoku-solver.key
chmod 640 $1/sudoku-solver.key