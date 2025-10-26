package main

import (
    "fmt"
    "math"
)

// 1. Простая функция без параметров и возвращаемого значения
func greet() {
    fmt.Println("Привет, мир!")
}

// 2. Функция с параметрами
func add(a int, b int) {
    fmt.Printf("Сумма: %d\n", a+b)
}

// 3. Функция с возвращаемым значением
func multiply(a int, b int) int {
    return a * b
}

// 4. Функция с несколькими возвращаемыми значениями
func divide(a float64, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("деление на ноль")
    }
    return a / b, nil
}

// 5. Именованные возвращаемые значения
func circleProps(radius float64) (area float64, circumference float64) {
    area = math.Pi * radius * radius
    circumference = 2 * math.Pi * radius
    return // Неявно возвращает area и circumference
}

// 6. Функция с переменным числом аргументов
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

// 7. Рекурсивная функция
func factorial(n int) int {
    if n == 0 {
        return 1
    }
    return n * factorial(n-1)
}

// 8. Функция как объект первого класса
var calculator = func(a, b int) (int, int) {
    return a + b, a - b
}

func main() {
    greet() // Вызов простой функции
    
    add(5, 3) // Вызов функции с параметрами
    
    result := multiply(4, 7) // Использование возвращаемого значения
    fmt.Printf("Умножение: %d\n", result)
    
    // Использование нескольких возвращаемых значений
    if quotient, err := divide(10, 2); err != nil {
        fmt.Println("Ошибка:", err)
    } else {
        fmt.Printf("Деление: %.2f\n", quotient)
    }
    
    // Именованные возвращаемые значения
    area, circ := circleProps(5)
    fmt.Printf("Площадь круга: %.2f\nДлина окружности: %.2f\n", area, circ)
    
    // Переменное число аргументов
    fmt.Printf("Сумма: %d\n", sum(1, 2, 3, 4, 5))
    
    // Рекурсия
    fmt.Printf("Факториал: %d\n", factorial(5))
    
    // Функция как значение
    sum, diff := calculator(10, 4)
    fmt.Printf("Сумма: %d, Разность: %d\n", sum, diff)
    
    // Анонимная функция
    func(message string) {
        fmt.Println("Анонимная функция:", message)
    }("сообщение")
}