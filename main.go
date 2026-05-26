package main

import "fmt"

func main() {

	idade := 16

	if idade >= 18 {
		fmt.Println("Maior de idade")
	} else if idade >= 16 {
		fmt.Println("Pode votar mas não pode dirigir")
	} else {
		fmt.Println("Menor de idade")
	}

	diaDaSemana := 3

	switch diaDaSemana {
	case 1:
		fmt.Println("Segunda feira")
	case 2:
		fmt.Println("Terça feira")
	case 3:
		fmt.Println("Quarta feira")
	case 4:
		fmt.Println("Quinta feira")
	case 5:
		fmt.Println("Sexta feira")
	case 6:
		fmt.Println(" Sábado")
	case 7:
		fmt.Println("Domingo")
	}

	/* Exercicios
	1 - Impar ou Par
	*/

	numero := 10

	if numero%2 == 0 {
		fmt.Println("É par")
	} else {
		fmt.Println("É impar")
	}

	/*
		2 - Imprimeir números de 1 a 10, mas só imprime números maiores que 5
	*/
	for i := 0; i < 11; i++ {
		if i >= 5 {
			fmt.Println(i)
		}
	}

	/*
		3 - Imprimir os números da lista, porém somente aqueles que forem maiores que 50.00
	*/
	precos := []float64{29.90, 75.00, 15.50, 120.00, 49.99, 55.00}

	for _, preco := range precos {
		if preco >= 50.00 {
			fmt.Println(preco)
		}
	}
}
