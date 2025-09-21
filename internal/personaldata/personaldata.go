package personaldata

import "fmt"

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	text := ""

	text += fmt.Sprintf("Имя: %s\n", p.Name)
	text += fmt.Sprintf("Вес: %.2f кг.\n", p.Weight)
	text += fmt.Sprintf("Рост: %.2f м.\n", p.Height)

	fmt.Print(text)
}
