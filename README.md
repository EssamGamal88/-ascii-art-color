# ASCII-Art Generator

![Go Version](https://img.shields.io/badge/Go-1.20%2B-00ADD8?style=flat&logo=go)
![Status](https://img.shields.io/badge/Status-Completed-success)

A command-line text processing tool written in Go. This program receives a string as an argument and outputs the string in a graphic representation using ASCII characters (Banner Format).

## 📋 Features

This tool implements the following text transformations:

### 1. Art Generation
* **Standard Banner:** Maps input characters to the specific graphical representation found in `standard.txt`.
    * *Height:* Each character is rendered with a height of 8 lines.
* **ASCII Mapping:** Calculates the precise line index for every printable ASCII character (from space to tilde).
    * *Formula:* `(ASCII_Value - 32) * 9 + 1`

### 2. Input Handling
* **Newline Support:** Correctly interprets `\n` sequences within the argument string to create multi-line ASCII art.
    * *Example:* `"Hello\nWorld"` prints on two separate lines.
* **Escaped Character Processing:** Handles escaped newlines (`\\n`) and replaces them with actual line breaks for rendering.

### 3. File System Interaction
* **Dynamic File Reading:** Reads the external `standard.txt` file at runtime to fetch character templates.
* **Error Handling:** Validates that the banner file exists and is readable before attempting execution.

## 🚀 Usage

### Prerequisites
* Go installed on your machine.
* The `standard.txt` file must be present in the project root directory.

### Running the Program
To use the tool, run the following command in your terminal:

```bash
go run . main.go "<your_string>"