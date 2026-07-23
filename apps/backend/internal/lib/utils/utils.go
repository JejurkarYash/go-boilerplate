package utils

import (
	"encoding/json"
	"fmt"
)

// utility function to print any thing to debug e.g => struct , slice , array etc
func PrintJSON(v interface{}) {
	json, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		fmt.Println("Error marsheling to JSON:", err)
	}

	fmt.Println("JSON:", string(json))
}
