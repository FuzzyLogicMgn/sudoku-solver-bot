package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime/pprof"
	"strings"

	"github.com/FuzzyLogicMgn/sudoku-solver/vision_opencv"
)

var debug = flag.Bool("debug", false, "debug mode")
var cpuProfile = flag.String("cpuprofile", "", "write cpu profile to file")
var botToken = flag.String("token", "", "tg bot token")
var webhookUrl = flag.String("webhookUrl", "", "tg bot url")
var certPath = flag.String("certPath", "", "tg bot cert path")
var keyPath = flag.String("keyPath", "", "tg bot key path")
var listenAddr = flag.String("listenAddr", "0.0.0.0:8080", "tg bot webhook listen address")

const TEXT_EXT = ".txt"
const ENV_VAR_PEFIX = "SUDOKU_SOLVER_"

func main() {
	flag.VisitAll(func(f *flag.Flag) {
		envVarName := ENV_VAR_PEFIX + strings.ToUpper(f.Name)
		if val, ok := os.LookupEnv(envVarName); ok {
			f.Value.Set(val)
		}
	})

	flag.Parse()
	if *debug {
		log.Println("Args:", flag.Args(), "debug:", *debug)
	}

	if *cpuProfile != "" {
		file, err := os.Create(*cpuProfile)
		if err != nil {
			log.Fatal(err)
		}
		err = pprof.StartCPUProfile(file)
		if err != nil {
			log.Fatal(err)
		}

		defer func() {
			file, err := os.Create("mem.pprof")
			if err != nil {
				log.Fatalln(err)
			}
			err = pprof.WriteHeapProfile(file)
			if err != nil {
				log.Fatalln(err)
			}
		}()

		defer pprof.StopCPUProfile()
	}

	defer vision_opencv.PrintProfile()

	if len(flag.Args()) == 0 {
		err := StartBot(*listenAddr)
		if err != nil {
			log.Fatalln(err)
		}
		return
	}

	inputPath := flag.Args()[0]
	file, err := os.Stat(inputPath)
	if err != nil {
		log.Fatalln(err)
	}
	if file.IsDir() {
		err := filepath.WalkDir(inputPath, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type().IsRegular() {
				processFile(p)
			}
			return nil
		})
		if err != nil {
			log.Fatalln(err)
		}
	} else {
		processFile(inputPath)
	}
}

func processFile(filePath string) {
	ext := strings.ToLower(path.Ext(filePath))
	switch {
	case ext == TEXT_EXT:
		processTextFile(filePath)
	case vision_opencv.IsImgExt(ext):
		res, err := vision_opencv.ParseSudokuImage(filePath, *debug)
		defer res.Close()
		if err != nil {
			log.Println(filePath, err)
			return
		}

		puzzle, solution, err := solveSudoku(res.SudokuLine)
		if err != nil {
			log.Println(filePath, err)
			return
		}
		fmt.Printf("%s\n%s", filePath, PrintSideBySide(puzzle, solution))

		fileDir := path.Dir(filePath)
		err = vision_opencv.WriteSolutionImage(res, solution.SudokuLine(), path.Join(fileDir, res.ImageId+"_solved.png"))
		if err != nil {
			log.Println(filePath, err)
			return
		}
	default:
		log.Println(filePath, "unsupported file extension")
	}
}

func processTextFile(inputFile string) {
	file, err := os.Open(inputFile)
	if err != nil {
		log.Println(err)
		return
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	var totalCnt, solvedCnt int

	for sc.Scan() {
		totalCnt++
		puzzle, solution, err := solveSudoku(sc.Text())
		if err != nil {
			log.Println(file.Name(), err)
			continue
		}
		if solution != nil {
			solvedCnt++
		}
		fmt.Print(PrintSideBySide(puzzle, solution))
	}
	if sc.Err() != nil {
		log.Fatalln(sc.Err())
	}
	fmt.Println(inputFile, "solved", solvedCnt, "of", totalCnt)
}

func solveSudoku(sudokuLine string) (puzzle Grid, solution Grid, err error) {
	puzzle, err = Parse(sudokuLine)
	if err != nil {
		return nil, nil, err
	}

	solution = solvePuzzle(puzzle)
	if solution == nil {
		err = fmt.Errorf("cannot solve sudoku")
	}
	return puzzle, solution, err
}
