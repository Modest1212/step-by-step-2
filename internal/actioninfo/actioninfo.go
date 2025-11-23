package actioninfo

import (
	"fmt"
	//почему-то пакеты daysteps и training исчезают
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функци
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			fmt.Println("Ошибка парсинга:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println("Ошибка получения информации:", err)
		} else {
			fmt.Println(info)
		}
	}
}
