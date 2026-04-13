package main

import "fmt"

type Operacion struct {
	operador    string
	operando1   float64
	operando2   float64
	resultado   float64
	esFactorial bool
}

func pow(base float64, exp int) float64 {
	if exp < 0 {
		return 0
	}
	result := 1.0
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

func factorial(n int) int {
	if n < 0 {
		return 0
	}
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}

func main() {
	var a, b float64
	var operacion string
	var continuar string
	var historial []Operacion

	fmt.Println("====CALCULADORA CIENTÍFICA v1.0====")
	for {
		fmt.Println("Ingresa el  primer número:")
		fmt.Scanln(&a)
		fmt.Println("Ingresa el segundo número:")
		fmt.Scanln(&b)
		fmt.Println("Ingresa la operaciòn (+, -, *, /, ^, !):")
		fmt.Scanln(&operacion)
		if operacion != "+" && operacion != "-" && operacion != "*" && operacion != "/" && operacion != "^" && operacion != "!" {
			fmt.Println("Error: operación no reconocida")
			continue
		}

		if operacion == "!" {
			fmt.Println("Ingresa el número:")
			fmt.Scanln(&a)
		} else {
			fmt.Println("Ingresa el  primer número:")
			fmt.Scanln(&a)
			fmt.Println("Ingresa el segundo número:")
			fmt.Scanln(&b)
		}

		var resultado float64
		esFactorial := false

		switch operacion {
		case "+":
			resultado = a + b
			fmt.Println("Resultado:", resultado)
		case "-":
			resultado = a - b
			fmt.Println("Resultado:", resultado)
		case "*":
			resultado = a * b
			fmt.Println("Resultado:", resultado)
		case "/":
			if b != 0 {
				resultado = a / b
				fmt.Println("Resultado:", resultado)
			} else {
				fmt.Println("Error: no se puede dividir entre cero")
				continue
			}
		case "^":
			exp := int(b)
			resultado = pow(a, exp)
			fmt.Println("Resultado:", resultado)
		case "!":
			n := int(a)
			resultado = float64(factorial(n))
			esFactorial = true
			fmt.Println("Resultado:", resultado)
		}

		// Guardar operación en el historial
		historial = append(historial, Operacion{
			operador:    operacion,
			operando1:   a,
			operando2:   b,
			resultado:   resultado,
			esFactorial: esFactorial,
		})

		fmt.Println("¿Otra operación? (s/n): ")
		fmt.Scanln(&continuar)

		if continuar != "s" && continuar != "S" {
			// Mostrar historial y total
			fmt.Println("\n====HISTORIAL DE OPERACIONES====")
			for i, op := range historial {
				if op.esFactorial {
					fmt.Printf("%d. %d! = %.0f\n", i+1, int(op.operando1), op.resultado)
				} else {
					fmt.Printf("%d. %.2f %s %.2f = %.2f\n", i+1, op.operando1, op.operador, op.operando2, op.resultado)
				}
			}
			fmt.Printf("\nTotal de operaciones realizadas: %d\n", len(historial))
			fmt.Println("¡Hasta luego!")
			break
		}
	}
}
