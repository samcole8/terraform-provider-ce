package main

import (
	"context"
	"fmt"

	"terraform-provider-ice/internal/client"
)

func main() {
	c := client.New("http://localhost:8080")

	payload := client.FlatConfig{
		Systems: []client.FlatSystem{
			{Name: "system_a", Host: "192.168.1.1", Username: "root", Password: "password"},
		},
		Capabilities: []client.FlatCapability{
			{Name: "cap_a", System: "system_a", Handler: "system_a", Cmd: "exit 0"},
		},
		Requirements: []client.FlatRequirement{
			{Name: "req_a", System: "system_a", Contract: "cap_a"},
		},
	}

	resp, err := c.SubmitConfig(context.Background(), payload)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Println("SUCCESS")
	fmt.Println("Warnings:", resp.Warnings)
	fmt.Println("Message:", resp.Message)
}
