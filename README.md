# ASCII-Art

## Description
**ascii-art** is a Go program that takes a string as input and prints it in a graphical ASCII representation. Each character is rendered using ASCII symbols, allowing you to display text in a large, stylized format.

This project supports:
- Letters (uppercase and lowercase)
- Numbers
- Spaces
- Special characters
- Newlines (`\n`) for multi-line text

The output is based on a banner file (`standard.txt`) with a height of 8 lines per character.

## Features
- Reads a banner file and maps characters to ASCII art  
- Handles multiple characters horizontally  
- Supports multi-line input with `\n`  
- Skips characters outside printable ASCII safely  
- Safe for empty input  

## Usage
```bash
go run . "Hello"
```
## Output

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
```

## Multi-line Input
```bash
go run . "Hello\nThere"
```
## Output:

```
[ASCII art for "Hello"]

[ASCII art for "There"]
```

## Banner Files
- `standard.txt` – default banner used in this project

- Other banners (e.g., `shadow.txt`, `thinkertoy.txt`) are optional

## Installation
Clone the repository:

```bash
git clone https://learn.zone01kisumu.ke/git/mnyawade/ascii-art
cd ascii-art
```
Ensure Go is installed:

```bash
go version
```
Run the program:

```bash
go run . "Your Text Here"
```
## Testing
Run unit tests (optional but recommended):

```bash
go test -v
```
Tests include:

- Character indexing
- Input splitting on \n
- Handling empty input
- Skipping invalid characters

## Project Structure
```
ascii-art/
├── main.go         # Main program
├── main_test.go    # Optional tests
├── standard.txt    # Banner file
└── README.md       # Project descrription
```
