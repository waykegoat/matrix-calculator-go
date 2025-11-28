package main

import (
	"fmt"
)

type Matrix struct {
	data [][]float64
	rows int
	cols int
}

func NewMatrix(rows, cols int) *Matrix {
	data := make([][]float64, rows)
	for i := range data {
		data[i] = make([]float64, cols)
	}
	return &Matrix{
		data: data,
		rows: rows,
		cols: cols,
	}
}

func InputMatrix(rows, cols int) *Matrix {
	matrix := NewMatrix(rows, cols)
	fmt.Printf("Введите элементы матрицы %dx%d:\n", rows, cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("Элемент [%d][%d]: ", i+1, j+1)
			fmt.Scan(&matrix.data[i][j])
		}
	}
	return matrix
}

func (m *Matrix) PrintMatrix() {
	for i := 0; i < m.rows; i++ {
		for j := 0; j < m.cols; j++ {
			fmt.Printf("%8.2f", m.data[i][j])
		}
		fmt.Println()
	}
}

func AddMatrix(a, b *Matrix) (*Matrix, error) {
	if a.rows != b.rows || a.cols != b.cols {
		return nil, fmt.Errorf("матрицы должны быть одного размера")
	}

	result := NewMatrix(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] + b.data[i][j]
		}
	}
	return result, nil
}

func MultiplyByScalar(matrix *Matrix, scalar float64) *Matrix {
	result := NewMatrix(matrix.rows, matrix.cols)
	for i := 0; i < matrix.rows; i++ {
		for j := 0; j < matrix.cols; j++ {
			result.data[i][j] = matrix.data[i][j] * scalar
		}
	}
	return result
}

func MultiplyMatrix(a, b *Matrix) (*Matrix, error) {
	if a.cols != b.rows {
		return nil, fmt.Errorf("количество столбцов первой матрицы должно равняться количеству строк второй матрицы")
	}

	result := NewMatrix(a.rows, b.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < b.cols; j++ {
			for k := 0; k < a.cols; k++ {
				result.data[i][j] += a.data[i][k] * b.data[k][j]
			}
		}
	}
	return result, nil
}

func GetMatrixSize() (int, int) {
	var rows, cols int
	for {
		fmt.Print("Введите количество строк матрицы (2 или 3): ")
		fmt.Scan(&rows)
		if rows == 2 || rows == 3 {
			break
		}
		fmt.Println("Ошибка: можно ввести только 2 или 3")
	}

	for {
		fmt.Print("Введите количество столбцов матрицы (2 или 3): ")
		fmt.Scan(&cols)
		if cols == 2 || cols == 3 {
			break
		}
		fmt.Println("Ошибка: можно ввести только 2 или 3")
	}

	return rows, cols
}

func main() {
	var choice int

	for {
		fmt.Println("\n=== КАЛЬКУЛЯТОР МАТРИЦ ===")
		fmt.Println("1. Сложение матриц")
		fmt.Println("2. Умножение матрицы на число")
		fmt.Println("3. Умножение матриц")
		fmt.Println("4. Выход")
		fmt.Print("Выберите операцию: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			additionOperation()
		case 2:
			scalarMultiplicationOperation()
		case 3:
			matrixMultiplicationOperation()
		case 4:
			fmt.Println("Выход из программы...")
			return
		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}

func additionOperation() {
	fmt.Println("\n--- СЛОЖЕНИЕ МАТРИЦ ---")

	fmt.Println("Первая матрица:")
	rows1, cols1 := GetMatrixSize()
	matrix1 := InputMatrix(rows1, cols1)

	fmt.Println("Вторая матрица:")
	rows2, cols2 := GetMatrixSize()
	matrix2 := InputMatrix(rows2, cols2)

	result, err := AddMatrix(matrix1, matrix2)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Println("\nПервая матрица:")
	matrix1.PrintMatrix()
	fmt.Println("\nВторая матрица:")
	matrix2.PrintMatrix()
	fmt.Println("\nРезультат сложения:")
	result.PrintMatrix()
}

func scalarMultiplicationOperation() {
	fmt.Println("\n--- УМНОЖЕНИЕ МАТРИЦЫ НА ЧИСЛО ---")

	fmt.Println("Матрица:")
	rows, cols := GetMatrixSize()
	matrix := InputMatrix(rows, cols)

	var scalar float64
	fmt.Print("Введите число для умножения: ")
	fmt.Scan(&scalar)

	result := MultiplyByScalar(matrix, scalar)

	fmt.Println("\nИсходная матрица:")
	matrix.PrintMatrix()
	fmt.Printf("\nЧисло: %.2f\n", scalar)
	fmt.Println("\nРезультат умножения:")
	result.PrintMatrix()
}

func matrixMultiplicationOperation() {
	fmt.Println("\n--- УМНОЖЕНИЕ МАТРИЦ ---")

	fmt.Println("Первая матрица:")
	rows1, cols1 := GetMatrixSize()
	matrix1 := InputMatrix(rows1, cols1)

	fmt.Println("Вторая матрица:")
	rows2, cols2 := GetMatrixSize()
	matrix2 := InputMatrix(rows2, cols2)

	result, err := MultiplyMatrix(matrix1, matrix2)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Println("\nПервая матрица:")
	matrix1.PrintMatrix()
	fmt.Println("\nВторая матрица:")
	matrix2.PrintMatrix()
	fmt.Println("\nРезультат умножения:")
	result.PrintMatrix()
}
