package personaldata

import "fmt"

type Personal struct {
	Name   string
	Age    int
	Weight float64
	Height float64
}

// Метод Print выводит информацию о пользоватлее
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
