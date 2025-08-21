package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	if len(dataset) == 0 {
		return
	}

	for _, s := range dataset {
		err := dp.Parse(s)
		if err != nil {
			log.Println("ошибка при обработке строки:", s)
			continue
		}
	}
	info, err := dp.ActionInfo()
	if err != nil {
		log.Println("ошибка при сформировании строки с информацией об активности")
	}
	fmt.Println(info)

}
