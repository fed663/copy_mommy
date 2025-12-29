package main

import (
	"copy_mommy/copy"
	"fmt"
)

func main() {
	cp := copy.CopyParent(nil) // Parent{}

	p := &copy.Parent{
		Name: "Harry",
		Children: []copy.Child{
			{
				Name: "Andy",
				Age:  18,
			},
		},
	}
	cp = copy.CopyParent(p)

	// при мутациях в копии "cp"
	// изначальная структура "p" не изменяется
	cp.Children[0] = copy.Child{}
	fmt.Println(p.Children) // [{Andy 18}]
}
