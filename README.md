
# Go Reloaded

Go Reloaded is a text-processing program written in Go. It reads text from an input file, applies different text transformations, and saves the processed result into an output file.

## Features

- Convert hexadecimal numbers to decimal using `(hex)`.
- Convert binary numbers to decimal using `(bin)`.
- Convert words to uppercase using `(up)`.
- Convert words to lowercase using `(low)`.
- Capitalize words using `(cap)`.
- Apply text modifiers to multiple preceding words using `(up, N)`, `(low, N)`, and `(cap, N)`.
- Fix punctuation spacing.
- Handle apostrophe spacing.
- Correct the use of `a` and `an` before vowel or h words.

## Technologies Used

- Go
- Go Standard Library

## Project Structure

```text
go-reloaded/
├── main.go
├── main_test.go
├── go.mod
├── sample.txt
├── result.txt
├── .gitignore
└── README.md
```

## How to Run

Clone the repository:

```bash
git clone https://github.com/emmanuellauloko240/GO-RELOADED
```

Navigate into the project folder:

```bash
cd go-reloaded
```

Run the program:

```bash
go run . sample.txt result.txt
```

The processed text will be saved in `result.txt`.

## Run Tests

```bash
go test ./...
```

## Build the Project

```bash
go build ./...
```
