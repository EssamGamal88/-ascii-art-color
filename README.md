# 🎨 ASCII Art Color

![Go Version](https://img.shields.io/badge/Go-1.20%2B-00ADD8?style=flat&logo=go)
![Status](https://img.shields.io/badge/Status-Completed-success)

A Go program that converts text into colored ASCII art. It supports direct text input, file input, and specific substring coloring.

## ⚙️ Workflow Steps

1.  **Argument Parsing**: The program reads command-line arguments. The last argument is treated as the **Input Source**.
2.  **Source Detection**:
    * It checks if the source is a file path.
    * **Smart File Logic**: If the file contains 2+ lines, the **first line** is treated as the substring to color, and the remaining lines are the text to print.
    * If not a file, it treats the argument as a raw string.
3.  **Normalization**: Converts Windows line endings (`\r\n`) to Unix (`\n`) for consistent processing.
4.  **Map Initialization**: Creates a `colorMap` (a list of color codes matching the text length).
5.  **Color Application**:
    * Iterates through flags (e.g., `--color=red`).
    * Finds the target characters in the text (entire text or specific substring).
    * Updates the `colorMap` indices with the corresponding ANSI color code.
6.  **Rendering**: The `ascii.PrintArt` function loops through the text and font file, applying the colors from the map while printing the ASCII characters slice by slice.

---

## 🚀 Run Code Types

### 1. Full Text Coloring
Colors the entire string provided.
```bash
go run . --color=red "hello world"
go run . --color=#ff0000 "Hex Red"
go run . --color="rgb(0, 255, 0)" "RGB Green"