package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

type Lead struct {
	ProjeAdi string `json:"proje_adi"`
}

func main() {
	data, err := ioutil.ReadFile("leads_data.json")
	if err != nil {
		log.Fatal(err)
	}

	var leads []Lead
	if err := json.Unmarshal(data, &leads); err != nil {
		log.Fatal(err)
	}

	projects := make(map[string]int)
	for _, l := range leads {
		projects[l.ProjeAdi]++
	}

	for p, c := range projects {
		fmt.Printf("'%s': %d\n", p, c)
	}
}
