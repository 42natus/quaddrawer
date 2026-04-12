# quad-drawer

## Description

A simple program that draws quadrilaterals of arbitrary sizes to the terminal, using diffferent symbols.

### Usage

The user can run the program using with a call following this form:
```
go run . quad{A..E} <width> <height>
```

#### Components of the call

- **`quad{A..E}`**: There are 5 quad functions—named alphabetically from `QuadA()` to `QuadE()`—that work the same way to draw quadrilaterals. The only difference between them is the different symbols OR the different patterns of the same symbols they use.

- **`<width>`**: This is a positive integer value that determines the width of the quadrilateral.

- **`<height>`**: This is a positive integer value that determines the height of the quadrilateral.

### Components of the quad-drawer program

1. `draw` package  
    - contains the `Quad{A..E}` functions which specify what symbols to draw quadrilaterals with and make calls to `Width()` and `Height()` as needed.
    - contains the `Width()` & `Height()` functions responsible for actually *drawing* the rectangle. Based on the quad function calling them, they will draw the same shape but with different symbols. `Width()` handles the top & bottom of the rectangle, while `Height()` handles the midsection of the rectangle.

### Symbols Used in Quad functions

- `QuadA()` uses "o", "-" and "|"

- `QuadB()` uses "/", "*", "\\".

- `QuadC()`, `QuadD()` & `QuadE()` all use "A", "B" and "C" but in different patterns.
