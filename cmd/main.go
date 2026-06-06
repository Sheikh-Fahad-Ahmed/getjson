package main

import (
	"fmt"

	"github.com/Sheikh-Fahad-Ahmed/getjson/internal/getter"
	"github.com/Sheikh-Fahad-Ahmed/getjson/internal/legacy"
)

func main(){
	data := `{"name":{"first":"Janet","last":"Prichard"},"age":47}`
	fmt.Println("Legacy")
	res := legacy.Legacy(data)
	fmt.Printf("inside main: %+v", res)

	fmt.Printf("\n\nParser")
	res = getter.GetJson(data, "name")
	fmt.Printf("\nParser result: %+v", res)
}