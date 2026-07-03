package main

import (
	"io/ioutil"
	"testing"
	"fmt"
)

func TestListFiles(t *testing.T) {
	files, err := ioutil.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		fmt.Println("FILE:", f.Name())
		if f.Name() == "connection.go" || f.Name() == "packets.go" || f.Name() == "driver.go" || f.Name() == "conn.go" {
			content, err := ioutil.ReadFile(f.Name())
			if err != nil {
				t.Log(err)
			} else {
				fmt.Printf("=== %s ===\n%s\n=== END %s ===\n", f.Name(), string(content), f.Name())
			}
		}
	}
	t.Fatal("force show output")
}
