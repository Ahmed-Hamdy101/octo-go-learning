# Chapter 8: Arrays

This chapter introduces fixed-size arrays in Go.

## Key ideas

- an array has a fixed length built into its type
- array elements are accessed with zero-based indexes
- array literals can assign values directly
- `len(array)` returns the number of elements
- `[]rune` can represent characters safely when working with Unicode text

## Example file

- `arrays.go`: creates and prints string and integer arrays
- `arrays.go`: demonstrates swapping two characters by their rune positions

## Run the example

```bash
cd ch8
go run arrays.go
```

Expected output:

```text
Animals: [lion tiger wolf cow elephant]
Numbers: [9999 2112]
Animal count: 5
"friend" with characters 2 and 3 swapped is "freind"
```

## What to learn

- declare an array and initialize it with values
- use an index to identify an array or rune position
- understand the difference between array length and a slice length
- validate indexes before modifying data
