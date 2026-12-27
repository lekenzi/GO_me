package main

import (
	"encoding/json"
	"fmt"
)

type Job struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Result   *string  `json:"result"`         // nil becomes null
	Tags     []string `json:"tags,omitempty"` // left out when empty
	internal int      // unexported: json never sees it
}

func main() {
	out, err := json.Marshal(Job{ID: "j1", Kind: "embed", internal: 7})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))

	var j Job
	err = json.Unmarshal([]byte(`{"id":"j2","knd":"typo","tags":["a"]}`), &j)
	fmt.Printf("%q %q %v %v\n", j.ID, j.Kind, j.Tags, err) // the typo passes silently

	err = json.Unmarshal([]byte(`{"id": 5}`), &j)
	fmt.Println(err != nil) // a wrong type is an error
}
