package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
)

func set_path(fileName string) string {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting cwd:", err)
		panic(err)
	}

	path := filepath.Join(cwd, "input", fileName)

	return path
}

func read_file(path string) (*bufio.Scanner, *os.File) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Error opening file:", err)
		panic(err)
	}

	return bufio.NewScanner(file), file
}

func solve1(day string) int {
	path := set_path(day)

	scanner, file := read_file(path)
	defer file.Close()

	var count int = 0
	var dial int = 50
	const mod int = 100

	for scanner.Scan() {
		line := scanner.Text()

		instruction := string(line[0])
		move, _ := strconv.Atoi(line[1:])
		// fmt.Println(move)

		if instruction == "R" {
			dial += move
		} else if instruction == "L" {
			dial -= move
		}

		dial = dial % mod
		if dial == 0 {
			count++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return count
}

func main() {
	var file string

	fmt.Println("Input the file name:")
	_, err := fmt.Scanln(&file)
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	ans := solve1(file)

	fmt.Println(ans)
}
